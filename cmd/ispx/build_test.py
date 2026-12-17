#!/usr/bin/env python3

import os
from pathlib import Path
import subprocess
import tempfile
import unittest


class BrowserLoaderTest(unittest.TestCase):
    def setUp(self):
        workspace = tempfile.TemporaryDirectory(prefix="spx loader ")
        self.addCleanup(workspace.cleanup)
        self.root = Path(workspace.name).resolve()
        self.module = self.root / "cmd" / "ispx"
        self.module.mkdir(parents=True)
        self.script = self.module / "build.sh"
        self.script.write_bytes(Path(__file__).with_name("build.sh").read_bytes())
        self.loader = self.module / "go.wasm.exec.js"
        self.source = self.root / "llgo" / "targets" / "wasm_exec.js"
        self.source.parent.mkdir(parents=True)
        self.source.write_text("class Go { static async runIR(bytes) {} }")
        self.env = dict(os.environ)
        self.env.pop("LLGO_ROOT", None)
        self.env.pop("SPX_ISPX_PROFILE", None)
        mock = self.root / "go"
        mock.write_text("#!/bin/sh\n[ \"$1\" = list ] && [ \"$2\" = -m ] || exit 1\necho \"$PWD/../../llgo\"\n")
        mock.chmod(0o755)
        self.env["PATH"] = str(self.root) + os.pathsep + self.env["PATH"]

    def build(self, *args, **env):
        return subprocess.run(["bash", self.script, *args], cwd=self.root,
                              env={**self.env, **env}, capture_output=True, text=True)

    def test_module_loader_and_local_checkout(self):
        for args, env in [((), {}), (("--base",), {"LLGO_ROOT": "llgo"})]:
            result = self.build(*args, **env)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(self.loader.read_bytes(), self.source.read_bytes())
            self.assertFalse((self.module / "ispx.wasm").exists())

    def test_reject_previous_loader(self):
        self.loader.write_text("previous")
        self.source.write_text("class Go {}")
        self.assertNotEqual(self.build().returncode, 0)
        self.assertEqual(self.loader.read_text(), "previous")

    def test_invalid_profile_and_help(self):
        for args in [("--ai",), ("--base", "--ai"), ("--unknown",)]:
            self.assertEqual(self.build(*args).returncode, 2)
        self.assertEqual(self.build(SPX_ISPX_PROFILE="other").returncode, 2)
        self.assertEqual(self.build("--help", LLGO_ROOT="missing").returncode, 0)
        self.assertFalse(self.loader.exists())


if __name__ == "__main__":
    unittest.main()
