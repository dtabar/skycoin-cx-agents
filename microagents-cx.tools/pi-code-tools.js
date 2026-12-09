// pi extension that gives pi the code tools of codingbench, run_cx and check.
// It takes their definitions from the backend and runs every call through
// it, so pi gets the names, schemas and outputs the ports get. codingbench
// sets CODE_TOOLS to the tools and CODE_TOOLS_COMMAND to the backend command
// inside pi's sandbox, see codingbench-code-tools.go.
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";

export default function (pi) {
	const words = (process.env.CODE_TOOLS_COMMAND || "").split(" ").filter((w) => w !== "");
	if (words.length === 0) {
		return;
	}
	const definitions = JSON.parse(execFileSync(words[0], [...words.slice(1), "-describe", "-tools", process.env.CODE_TOOLS], { encoding: "utf8" }));
	for (const d of definitions) {
		pi.registerTool({
			name: d.name,
			label: d.name,
			description: d.description,
			parameters: d.input_schema,
			// pi runs the calls of one reply in parallel, so run_cx could start before
			// a write in the same reply landed. sequential makes pi run that reply in order.
			executionMode: "sequential",
			async execute(toolCallId, params) {
				const dir = mkdtempSync("/tmp/code-tool-");
				try {
					const input = join(dir, "input.json");
					writeFileSync(input, JSON.stringify(params ?? {}));
					const output = execFileSync(words[0], [...words.slice(1), "-name", d.name, "-input", input], { encoding: "utf8", maxBuffer: 1 << 20 });
					return { content: [{ type: "text", text: output }], details: {} };
				} finally {
					rmSync(dir, { recursive: true, force: true });
				}
			},
		});
	}
}
