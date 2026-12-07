#!/usr/bin/env python3
"""Run one fresh, file-based CX role through a private backendstore proxy.

Python 3.10+, macOS/Linux. See README.md. Only the proxy receives the API key.
"""
import argparse
import json
import os
from pathlib import Path, PurePosixPath
import shlex
import shutil
import signal
import subprocess
import time


def AgentEnvironmentRead():
    return {Key: os.environ[Key] for Key in
            ("PATH", "HOME", "LANG", "LC_ALL", "TZ", "TMPDIR") if Key in os.environ}


def AgentInputsCopy(SourceDirectory, SandboxDirectory):
    if SourceDirectory.is_symlink() or not SourceDirectory.is_dir():
        raise ValueError("input-directory must be a real directory, not a symlink")
    SourcePaths = list(SourceDirectory.rglob("*"))
    for SourcePath in SourcePaths:
        if SourcePath.is_symlink() or not (SourcePath.is_dir() or SourcePath.is_file()):
            raise ValueError("inputs must contain only regular files and directories")
    SandboxDirectory.mkdir()
    for SourcePath in SourcePaths:
        DestinationPath = SandboxDirectory / SourcePath.relative_to(SourceDirectory)
        if SourcePath.is_dir():
            DestinationPath.mkdir(parents=True, exist_ok=True)
        else:
            DestinationPath.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(SourcePath, DestinationPath)


def AgentCommandStop(Command):
    if Command is None or Command.poll() is not None:
        return
    # Each child owns its session; also stop a pending backendstore post child.
    try:
        os.killpg(Command.pid, signal.SIGTERM)
    except ProcessLookupError:
        Command.wait()
        return
    try:
        Command.wait(timeout=5)
    except subprocess.TimeoutExpired:
        os.killpg(Command.pid, signal.SIGKILL)
        Command.wait()


def AgentRoleRun(Options):
    RepositoryDirectory = Options.repository.resolve()
    RuntimePath = RepositoryDirectory / "build/microagents/cx"
    BackendPath = RepositoryDirectory / "build/microagents/backendstore"
    for ExecutablePath in (RuntimePath, BackendPath):
        if not ExecutablePath.is_file():
            raise ValueError("run make cx tools first: " + str(ExecutablePath))
    PromptText = Options.prompt.read_text()
    ProviderKey = os.environ.get(Options.api_key_env, "") if Options.api_key_env else ""
    if Options.api_key_env and not ProviderKey:
        raise ValueError("missing credential environment variable: " + Options.api_key_env)
    WorkDirectory = Options.work.absolute()
    WorkDirectory.mkdir(parents=True, exist_ok=False)
    AgentInputsCopy(Options.input_directory.absolute(), WorkDirectory / "spiffs")
    ImagePaths = []
    for RelativeText in Options.image:
        RelativePath = PurePosixPath(RelativeText)
        if (RelativePath.is_absolute() or ".." in RelativePath.parts or
                "," in RelativeText or "\\" in RelativeText):
            raise ValueError("image must be a relative staged path without '..', ',' or '\\'")
        if not (WorkDirectory / "spiffs" / RelativeText).is_file():
            raise ValueError("image is not in the staged inputs: " + RelativeText)
        ImagePaths.append("/spiffs/" + RelativePath.as_posix())
    AgentEnvironment = AgentEnvironmentRead()
    BackendEnvironment = dict(AgentEnvironment)
    BackendEnvironment["CX_WORKFLOW_PROVIDER_KEY"] = ProviderKey
    AddressPath = WorkDirectory / "backend.address"
    BackendCommand = AgentCommand = None
    StartedAt = time.monotonic()
    try:
        with (WorkDirectory / "backend.log").open("w") as BackendLog:
            BackendCommand = subprocess.Popen([
                str(BackendPath), "serve", "-memo=false", "-provider", Options.provider,
                "-upstream", Options.upstream, "-model", Options.model,
                "-api-key-env", "CX_WORKFLOW_PROVIDER_KEY",
                "-max-tokens", str(Options.max_tokens), "-listen", "127.0.0.1:0",
                "-address-file", str(AddressPath)], cwd=WorkDirectory,
                env=BackendEnvironment, stdout=BackendLog, stderr=BackendLog,
                start_new_session=True)
            for Attempt in range(100):
                if AddressPath.exists():
                    break
                if BackendCommand.poll() is not None:
                    raise RuntimeError("proxy failed; inspect backend.log")
                time.sleep(0.1)
            else:
                raise RuntimeError("proxy startup timed out")
            Arguments = [str(RuntimePath), "--enable=file,net,osproc", "--heap-max=256M",
                         "--sandbox=" + str(WorkDirectory),
                         str(RepositoryDirectory / "t0-cx-agent-cx"),
                         "++task=" + PromptText, "++model-name=" + Options.model,
                         "++model-backend-url=" + AddressPath.read_text().strip(),
                         "++host-client-command=" + shlex.quote(str(BackendPath)),
                         "++host-calls=record", "++recording-file=tape.txt",
                         "++transcript-file=transcript.txt", "++round-timings-file=timings.txt"]
            if ImagePaths:
                Arguments.append("++image-paths=" + ",".join(ImagePaths))
            with (WorkDirectory / "stdout.txt").open("w") as StandardOutput, \
                    (WorkDirectory / "stderr.txt").open("w") as StandardError:
                AgentCommand = subprocess.Popen(Arguments, cwd=WorkDirectory,
                    env=AgentEnvironment, stdout=StandardOutput, stderr=StandardError,
                    start_new_session=True)
                ExitCode = AgentCommand.wait(timeout=Options.timeout)
            (WorkDirectory / "run.json").write_text(json.dumps({
                "model": Options.model, "provider": Options.provider,
                "max_reply_tokens": Options.max_tokens, "image_paths": ImagePaths,
                "exit_code": ExitCode, "elapsed_seconds": time.monotonic() - StartedAt,
                "cost_usd": None}, indent=2))
            return ExitCode
    finally:
        AgentCommandStop(AgentCommand)
        AgentCommandStop(BackendCommand)


def AgentArgumentsRead():
    ArgumentsParser = argparse.ArgumentParser(description=__doc__)
    ArgumentsParser.add_argument("--repository", type=Path, default=Path(__file__).resolve().parent.parent)
    ArgumentsParser.add_argument("--work", type=Path, required=True, help="new directory; never reused")
    ArgumentsParser.add_argument("--input-directory", type=Path, required=True, help="only files this role may see")
    ArgumentsParser.add_argument("--prompt", type=Path, required=True, help="UTF-8 task text")
    ArgumentsParser.add_argument("--image", action="append", default=[], help="relative staged path, repeated in presentation order")
    ArgumentsParser.add_argument("--model", required=True)
    ArgumentsParser.add_argument("--upstream", required=True, help="full provider completion endpoint")
    ArgumentsParser.add_argument("--provider", choices=["openai", "anthropic", "openrouter"], default="openai")
    ArgumentsParser.add_argument("--api-key-env", default="OPENAI_API_KEY", help="empty string for a server with no authentication")
    ArgumentsParser.add_argument("--max-tokens", type=int, default=16000)
    ArgumentsParser.add_argument("--timeout", type=float, default=1800)
    Options = ArgumentsParser.parse_args()
    if Options.max_tokens <= 0 or Options.timeout <= 0:
        ArgumentsParser.error("max-tokens and timeout must be positive")
    return Options


if __name__ == "__main__":
    raise SystemExit(AgentRoleRun(AgentArgumentsRead()))
