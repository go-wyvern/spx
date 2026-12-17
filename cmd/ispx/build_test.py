#!/usr/bin/env python3

import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


class InterpreterBuildTest(unittest.TestCase):
    def setUp(self):
        workspace = tempfile.TemporaryDirectory(prefix="spx interpreter build ")
        self.addCleanup(workspace.cleanup)
        self.root = Path(workspace.name).resolve()
        self.module = self.root / "cmd" / "ispx"
        self.module.mkdir(parents=True)
        self.script = self.module / "build.sh"
        self.script.write_bytes(Path(__file__).with_name("build.sh").read_bytes())
        self.output = self.module / "ispx.wasm"
        self.loader = self.module / "go.wasm.exec.js"
        self.log = self.root / "calls.jsonl"
        self.bin = self.root / "bin"
        self.bin.mkdir()
        self.env = dict(os.environ)
        for key in ("SPX_ISPX_PROFILE", "LLGO", "LLGO_ROOT"):
            self.env.pop(key, None)
        self.env.update({
            "PATH": f"{self.bin}{os.pathsep}{self.env['PATH']}",
            "MOCK_LOG": str(self.log),
            "GOOS": "linux", "GOARCH": "arm64", "CGO_ENABLED": "0",
            "GOWORK": str(self.root / "go.work"),
        })
        for command in ("go", "llgo"):
            tool = self.bin / command
            tool.write_text(f"#!{sys.executable}\n" + r'''import json
import os
from pathlib import Path
import sys

args = sys.argv[1:]
call = {
    "directory": str(Path.cwd()),
    "command": str(Path(__file__)),
    "arguments": args,
    "environment": {key: os.environ.get(key) for key in ("GOOS", "GOARCH", "GOWORK", "CGO_ENABLED", "LLGO_ROOT")},
}
with Path(os.environ["MOCK_LOG"]).open("a", encoding="utf-8") as log:
    log.write(json.dumps(call) + "\n")
output = Path(args[args.index("-o") + 1])
if Path(__file__).name == "go":
    output.write_bytes(Path(__file__).read_bytes())
    output.chmod(0o755)
else:
    output.write_text("new wasm")
    if not os.environ.get("MOCK_SKIP_JS"):
        output.with_name("wasm_exec.js").write_text("LLGo loader")
    sys.exit(int(os.environ.get("MOCK_EXIT", "0")))
''', encoding="utf-8")
            tool.chmod(0o755)

    def build(self, *arguments, **overrides):
        self.log.unlink(missing_ok=True)
        return subprocess.run(
            ["bash", str(self.script), *arguments], cwd=self.root,
            env={**self.env, **overrides}, capture_output=True, text=True,
        )

    def calls(self):
        return [json.loads(line) for line in self.log.read_text().splitlines()]

    def test_default_build_uses_llgo_and_its_loader(self):
        for args in ((), ("--base",)):
            with self.subTest(args=args):
                result = self.build(*args)
                self.assertEqual(result.returncode, 0, result.stderr)
                call, = self.calls()
                self.assertEqual(call["command"], str(self.bin / "llgo"))
                self.assertEqual(call["directory"], str(self.module))
                self.assertEqual(call["arguments"][0], "build")
                self.assertEqual(call["arguments"][-1], ".")
                self.assertEqual(call["environment"]["GOOS"], "js")
                self.assertEqual(call["environment"]["GOARCH"], "wasm")
                self.assertEqual(call["environment"]["GOWORK"], self.env["GOWORK"])
                self.assertEqual(self.output.read_text(), "new wasm")
                self.assertEqual(self.loader.read_text(), "LLGo loader")

    def test_local_checkout_builds_a_native_compiler(self):
        checkout = self.root / "llgo source"
        checkout.mkdir()
        result = self.build(LLGO_ROOT=checkout.name)
        self.assertEqual(result.returncode, 0, result.stderr)
        compiler, host = self.calls()
        self.assertEqual(compiler["directory"], str(checkout))
        self.assertEqual(compiler["arguments"][-1], "./cmd/llgo")
        self.assertIsNone(compiler["environment"]["GOOS"])
        self.assertIsNone(compiler["environment"]["GOARCH"])
        self.assertEqual(compiler["environment"]["CGO_ENABLED"], "1")
        self.assertEqual(compiler["environment"]["GOWORK"], "off")
        args = compiler["arguments"]
        self.assertEqual(host["command"], args[args.index("-o") + 1])
        self.assertEqual(host["environment"]["LLGO_ROOT"], str(checkout))
        self.assertEqual(host["environment"]["GOWORK"], self.env["GOWORK"])

    def test_explicit_compiler_takes_precedence(self):
        result = self.build(LLGO="bin/llgo", LLGO_ROOT=str(self.root))
        self.assertEqual(result.returncode, 0, result.stderr)
        call, = self.calls()
        self.assertEqual(call["command"], str(self.bin / "llgo"))

    def test_invalid_profiles_do_not_invoke_compiler(self):
        for profile, arguments in (
            ("unknown", ()), ("ai", ()), ("base", ("--ai",)),
            ("base", ("--unknown",)), ("base", ("--base", "--ai")),
        ):
            with self.subTest(profile=profile, arguments=arguments):
                result = self.build(*arguments, SPX_ISPX_PROFILE=profile)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertTrue(result.stderr)
                self.assertFalse(self.log.exists())

    def test_help_does_not_require_a_compiler(self):
        result = self.build("--help", LLGO_ROOT="missing")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Usage:", result.stdout)
        self.assertFalse(self.log.exists())

    def test_failure_or_missing_loader_preserves_the_pair(self):
        self.output.write_text("previous wasm")
        self.loader.write_text("previous loader")
        for options, code in (({"MOCK_EXIT": "7"}, 7), ({"MOCK_SKIP_JS": "1"}, 1)):
            with self.subTest(options=options):
                result = self.build(**options)
                self.assertEqual(result.returncode, code, result.stderr)
                self.assertEqual(self.output.read_text(), "previous wasm")
                self.assertEqual(self.loader.read_text(), "previous loader")


if __name__ == "__main__":
    unittest.main()
