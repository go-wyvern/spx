# 用 LLGo 在浏览器运行 SPX

同一份 `ispx.wasm` 可以编译源码，也可以重放已保存的游戏。宿主用 `interp.NewContext(interp.JIT)` 选择浏览器编译策略，`ctx.Run(code)` 根据内容识别动态 Wasm 和解释器 IR。项目只应使用可信的代码和资源。

## 编译宿主

使用 [go.mod](go.mod) 锁定的 LLGo 提交及其 runtime。构建机器需要 Go 1.27、LLVM、Emscripten 和 LLGo 配套的 Binaryen。将 `LLGO_ROOT` 指向该提交的检出目录，按 LLGo 仓库 `benchmark/wasm/lli/README.md` 的 4.2 和 5.2 节准备 WASI 静态库。然后从 SPX 根目录运行

```sh
export GOWORK=off
export LLGO_LLI_ARCHIVE="$LLGO_ROOT/benchmark/wasm/lli/build/liblli-compiler.a"
bash cmd/ispx/build.sh --base
cp cmd/ispx/ispx.wasm cmd/ispx/web/game.js "${SITE:?}/"
cp cmd/ispx/wasm_exec.js "$SITE/go.wasm.exec.js"
```

`SITE` 是与当前 SPX 引擎兼容的 Web 导出目录。`build.sh` 调用 LLGo 的 `llihost` 和 `wasmimports`，从同一组包生成注册代码和类型元数据。两者都编进宿主，Web 部署时无需单独分发。宿主依赖或工具链变更后请重新构建并更新配套加载器，再重新生成游戏模块。

## 从源码和保存的产物运行

- 编辑时，把项目源码及资源打进 `game.zip`。网页的 `ispx_build` 通过 `BuildFS` 读取源码，XGo 生成 Go 代码，`ctx.Compile` 在宿主中编译和链接。`ispx_start` 随后调用 `Run`。若使用 Go API，可以保留 `code, err := ispx.Build(files)` 返回的字节，检查错误后调用 `ispx.Run(code)`。
- 发布时，把保存的动态模块放在 ZIP 根目录的 `game.wasm`，或把 LLGo 解释器的 LLVM IR 放在 `game.ll`。`BuildFS` 依次查找 `game.wasm`、`game.ll`、`game.llgo`。已有产物会跳过源码编译。编辑源码前请移除旧产物。资源仍按原有方式加载。
- `game.llgo` 兼容已有项目。宿主拒绝内含独立运行时的旧 `LLGOWM01` 镜像。动态模块和宿主共用线性内存、函数表和 Go 运行时。Godot 仍使用自己的 `engine.wasm`。

也可以在桌面端为同一份宿主预编译项目。以下命令从 SPX 根目录运行，使用带 `dylink.0` 的动态 Wasm 格式。

```sh
project="$PWD/tutorial/02-Dragon"
bundle="$(mktemp -d)"
go -C cmd/ispx run . -o "$bundle/game.wasm" "$project"
cp -R "$project/assets" "$bundle/"
(cd "$bundle" && zip -qr game.zip game.wasm assets)
cp "$bundle/game.zip" "${SITE:?}/"
```

使用开启 COOP 和 COEP 的站点。`cmd/spx` 导出时可能覆盖本地构建的文件。浏览器编译支持 LLGo 的脚本子集，同步编译耗时取决于项目。发布构建省略部分调用位置信息。这里的流程针对普通 Web，未覆盖 Worker、小游戏、小程序、原生启动器或 AI 配置。
