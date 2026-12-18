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
        (self.module / "ai").mkdir(parents=True)
        self.script = self.module / "build.sh"
        self.script.write_text(Path(__file__).with_name("build.sh").read_text(encoding="utf-8"), encoding="utf-8")
        self.output = self.module / "ispx.wasm"
        self.loader = self.module / "wasm_exec.js"
        self.log = self.root / "llgo-calls.jsonl"
        self.other_directory = self.root / "other working directory"
        self.other_directory.mkdir()
        self.bin = self.root / "bin"
        self.bin.mkdir()
        self.llgo = self.bin / "llgo"
        self.llgo.write_text(f"#!{sys.executable}\n" + r'''import json
import os
from pathlib import Path
import sys

args = sys.argv[1:]
call = {
    "directory": str(Path.cwd()),
    "arguments": args,
    "environment": {key: os.environ.get(key) for key in ("GOOS", "GOARCH", "GOWORK", "GOTOOLCHAIN", "CGO_ENABLED")},
}
with Path(os.environ["MOCK_LLGO_LOG"]).open("a", encoding="utf-8") as log:
    log.write(json.dumps(call) + "\n")
code = int(os.environ["MOCK_LLGO_EXIT"])
if code:
    sys.exit(code)
out = Path(args[args.index("-o") + 1])
out.write_text(Path.cwd().name, encoding="utf-8")
owner = os.environ.get("MOCK_LLGO_OWNER", out.name)
if owner:
    out.with_name("wasm_exec.js").write_text(f"// llgo-wasm: {owner}\n", encoding="utf-8")
''', encoding="utf-8")
        self.llgo.chmod(0o755)
        self.archive = self.root / "liblli-compiler.a"
        self.archive.touch()
        go = self.bin / "go"
        go.write_text(f"#!{sys.executable}\n" + r'''import os, sys
from pathlib import Path
assert os.getenv("GOOS") is None and os.getenv("GOARCH") is None
assert sys.argv[1] == "run"
assert sys.argv[2] in ("github.com/xgo-dev/llgo/chore/llihost", "github.com/xgo-dev/llgo/chore/wasmimports")
Path(sys.argv[sys.argv.index("-o") + 1]).touch()
''', encoding="utf-8")
        go.chmod(0o755)

    def build(self, *arguments, profile=None, llgo_exit=0, toolchain="go1.26.2", llgo=None, owner=None):
        self.log.unlink(missing_ok=True)
        environment = dict(os.environ)
        for key in ("SPX_ISPX_PROFILE", "LLGO", "MOCK_LLGO_OWNER"):
            environment.pop(key, None)
        if llgo is not None:
            environment["LLGO"] = str(llgo)
        if owner is not None:
            environment["MOCK_LLGO_OWNER"] = owner
        environment.update({
            "PATH": f"{self.bin}{os.pathsep}{environment['PATH']}",
            "MOCK_LLGO_LOG": str(self.log),
            "LLGO_LLI_ARCHIVE": str(self.archive),
            "MOCK_LLGO_EXIT": str(llgo_exit),
            "GOOS": "linux", "GOARCH": "arm64",
            "GOWORK": "off", "GOTOOLCHAIN": toolchain, "CGO_ENABLED": "0",
        })
        if profile is not None:
            environment["SPX_ISPX_PROFILE"] = profile
        return subprocess.run(
            ["bash", str(self.script), *arguments], cwd=self.other_directory,
            env=environment, capture_output=True, text=True,
        )

    def test_profiles_build_matching_host_and_loader_from_any_directory(self):
        for profile, arguments in (
            (None, ()), ("", ()), ("base", ()),
            (None, ("--base",)), ("ai", ("--base",)), ("unknown", ("--base",)),
        ):
            with self.subTest(profile=profile, arguments=arguments):
                result = self.build(*arguments, profile=profile)
                self.assertEqual(result.returncode, 0, result.stderr)
                calls = self.log.read_text(encoding="utf-8").splitlines()
                self.assertEqual(len(calls), 1)
                call = json.loads(calls[0])
                self.assertEqual(call["directory"], str(self.module))
                self.assertEqual(call["arguments"], [
                    "build", "-tags=llgo.lli,llgo.wasmcompiler,llgo.dylink,llgo.wasm.fibercache,llgo.wasm.nocallers",
                    "-pclntab=none", "-O1", "-goroutine-stack-size=512KB", "-o", str(self.output), ".",
                ])
                self.assertEqual(call["environment"], {
                    "GOOS": "js", "GOARCH": "wasm",
                    "GOWORK": "off", "GOTOOLCHAIN": "go1.26.2", "CGO_ENABLED": "0",
                })
                self.assertTrue((self.module / "register_js_wasm.go").is_file())
                self.assertTrue((self.module / "imports.zip").is_file())
                self.assertEqual(self.output.read_text(encoding="utf-8"), "ispx")
                self.assertEqual(self.loader.read_text(), "// llgo-wasm: ispx.wasm\n")
                self.assertEqual(list(self.root.rglob("*.wasm")), [self.output])

    def test_split_build_keeps_the_two_loaders_with_their_hosts(self):
        result = self.build("--split")
        self.assertEqual(result.returncode, 0, result.stderr)
        compiler, runtime = [json.loads(line)["arguments"] for line in self.log.read_text().splitlines()]
        for args, directory in ((compiler, self.module / "compiler"), (runtime, self.module)):
            self.assertEqual(args[args.index("-o") + 1], str(directory / "ispx.wasm"))
            self.assertEqual((directory / "wasm_exec.js").read_text(), "// llgo-wasm: ispx.wasm\n")
            self.assertIn("llgo.dylink", args[1])
        self.assertIn("llgo.wasmcompiler", compiler[1])
        self.assertNotIn("llgo.wasmcompiler", runtime[1])
        self.assertNotIn("llgo.lli", runtime[1])
        self.assertIn("-O3", runtime)

    def test_missing_compiler_archive(self):
        self.archive.unlink()
        result = self.build()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("LLGO_LLI_ARCHIVE", result.stderr)
        self.assertFalse(self.log.exists())

    def test_llgo_override_accepts_paths_with_spaces(self):
        custom = self.other_directory / "custom llgo"
        self.llgo.rename(custom)
        for path in (custom, "./custom llgo"):
            with self.subTest(path=path):
                result = self.build(llgo=path)
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertTrue(self.loader.is_file())

    def test_missing_or_wrong_loader_cannot_be_paired_with_host(self):
        for owner in ("", "other.wasm"):
            with self.subTest(owner=owner):
                result = self.build(owner=owner)
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("matching LLGo loader", result.stderr)

    def test_invalid_profile_or_arguments_do_not_invoke_llgo(self):
        for profile, arguments in (
            ("unknown", ()), (None, ("--unknown",)), (None, ("",)),
            ("ai", ()), (None, ("--ai",)), ("base", ("--ai",)),
            (None, ("--base", "--ai")), (None, ("--help", "--base")),
        ):
            with self.subTest(profile=profile, arguments=arguments):
                result = self.build(*arguments, profile=profile)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertTrue(result.stderr)
                self.assertFalse(self.log.exists())
                self.assertFalse(self.output.exists())

    def test_help_does_not_require_a_valid_profile_or_ai_module(self):
        (self.module / "ai").rmdir()
        for argument in ("-h", "--help"):
            with self.subTest(argument=argument):
                result = self.build(argument, profile="unknown")
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertIn("Usage:", result.stdout)
                self.assertFalse(self.log.exists())

    def test_installer_can_select_the_llgo_module_toolchain(self):
        (self.module / "ai").rmdir()
        result = self.build(toolchain="go1.26.5")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(self.log.read_text())["environment"]["GOTOOLCHAIN"], "go1.26.5+auto")

    def test_llgo_build_failure_preserves_the_exit_code(self):
        for arguments in ((), ("--base",)):
            with self.subTest(arguments=arguments):
                result = self.build(*arguments, llgo_exit=7)
                self.assertEqual(result.returncode, 7, result.stderr)
                self.assertEqual(len(self.log.read_text(encoding="utf-8").splitlines()), 1)
                self.assertFalse(self.output.exists())


if __name__ == "__main__":
    unittest.main()
