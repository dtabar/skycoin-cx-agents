"""Local-only smoke test. Needs make cx tools; no provider account or paid calls."""
import base64
import http.server
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
import threading
import unittest
from unittest import mock
import urllib.error
import urllib.request

RepositoryDirectory = Path(__file__).resolve().parent.parent
LauncherPath = Path(__file__).with_name("role_run.py")
ModuleSpec = importlib.util.spec_from_file_location("role_run", LauncherPath)
LauncherModule = importlib.util.module_from_spec(ModuleSpec)
ModuleSpec.loader.exec_module(LauncherModule)
PictureBytes = base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/l9sAAAAASUVORK5CYII=")


class AgentRoleSmokeTest(unittest.TestCase):
    def setUp(self):
        self.Workspace = tempfile.TemporaryDirectory(prefix="cx-role-smoke-")
        self.Root = Path(self.Workspace.name)
        self.Inputs = self.Root / "inputs"
        self.Inputs.mkdir()
        (self.Inputs / "reference.png").write_bytes(PictureBytes)
        self.Prompt = self.Root / "prompt.txt"
        self.Prompt.write_text("Write /spiffs/answer.txt with READY, then reply DONE.")
        self.Requests = []
        Requests = self.Requests

        class Provider(http.server.BaseHTTPRequestHandler):
            def log_message(self, *Arguments):
                pass

            def do_POST(self):
                Body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                Requests.append((Body, self.headers.get("Authorization")))
                Completed = any(Turn["role"] == "tool" for Turn in Body["messages"])
                if Completed:
                    ReplyTurn = {"role": "assistant", "content": "DONE"}
                else:
                    ReplyTurn = {"role": "assistant", "content": None, "tool_calls": [{
                        "id": "write1", "type": "function", "function": {"name": "write_file",
                        "arguments": json.dumps({"path": "/spiffs/answer.txt", "content": "READY"})}}]}
                Reply = json.dumps({"id": "local-smoke", "model": "test-vision", "choices": [{
                    "index": 0, "message": ReplyTurn,
                    "finish_reason": "stop" if Completed else "tool_calls"}],
                    "usage": {"prompt_tokens": 10, "completion_tokens": 2}}).encode()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(Reply)))
                self.end_headers()
                self.wfile.write(Reply)

        self.Provider = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Provider)
        self.Thread = threading.Thread(target=self.Provider.serve_forever, daemon=True)
        self.Thread.start()

    def tearDown(self):
        self.Provider.shutdown()
        self.Provider.server_close()
        self.Thread.join()
        self.Workspace.cleanup()

    def LauncherRun(self):
        return subprocess.run(["python3", str(LauncherPath), "--repository", str(RepositoryDirectory),
            "--work", str(self.Root / "call"), "--input-directory", str(self.Inputs),
            "--prompt", str(self.Prompt), "--image", "reference.png", "--model", "test-vision",
            "--upstream", f"http://127.0.0.1:{self.Provider.server_port}/v1/chat/completions",
            "--api-key-env", "CX_SMOKE_KEY", "--timeout", "45"],
            env=dict(os.environ, CX_SMOKE_KEY="local-test-only"), capture_output=True, text=True, timeout=60)

    def test_native_image_write_record_and_proxy_shutdown(self):
        Reply = self.LauncherRun()
        self.assertEqual(Reply.returncode, 0, Reply.stderr)
        Call = self.Root / "call"
        self.assertEqual((Call / "spiffs/answer.txt").read_text(), "READY")
        self.assertIn("DONE", (Call / "transcript.txt").read_text())
        self.assertIn("net-image", (Call / "tape.txt").read_text())
        self.assertEqual(len(self.Requests), 2)
        Body, Authorization = self.Requests[0]
        self.assertEqual(Authorization, "Bearer local-test-only")
        self.assertEqual(Body["model"], "test-vision")
        self.assertEqual(Body["max_tokens"], 16000)
        Pictures = [Block for Turn in Body["messages"] if isinstance(Turn.get("content"), list)
                    for Block in Turn["content"] if Block.get("type") == "image_url"]
        self.assertEqual(len(Pictures), 1)
        self.assertEqual(base64.b64decode(Pictures[0]["image_url"]["url"].split(",", 1)[1]), PictureBytes)
        for Artifact in Call.rglob("*"):
            if Artifact.is_file():
                self.assertNotIn(b"local-test-only", Artifact.read_bytes())
        with self.assertRaises(urllib.error.URLError):
            urllib.request.urlopen((Call / "backend.address").read_text().strip(), timeout=1)
        Again = self.LauncherRun()
        self.assertNotEqual(Again.returncode, 0)
        self.assertEqual(len(self.Requests), 2)
        self.assertEqual((Call / "spiffs/answer.txt").read_text(), "READY")

    def test_symlink_inputs_rejected_before_provider_call(self):
        Outside = self.Root / "outside.txt"
        Outside.write_text("not an input")
        (self.Inputs / "link.txt").symlink_to(Outside)
        Reply = self.LauncherRun()
        self.assertNotEqual(Reply.returncode, 0)
        self.assertFalse(self.Requests)

    def test_agent_environment_excludes_credentials(self):
        with mock.patch.dict(os.environ, {"OPENAI_API_KEY": "secret", "CX_SMOKE_KEY": "secret"}):
            Environment = LauncherModule.AgentEnvironmentRead()
            self.assertNotIn("OPENAI_API_KEY", Environment)
            self.assertNotIn("CX_SMOKE_KEY", Environment)


if __name__ == "__main__":
    unittest.main()
