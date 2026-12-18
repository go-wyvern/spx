# 用 LLGo 在浏览器运行 SPX

## 5.11 · 普通 Web 模式

`spx runweb` 和 `spx exportweb` 使用 [LLGo 5.10](https://github.com/go-wyvern/llgo/commit/dc67e50373152423b15cfa0791b374ccd3652849)。CLI 创建网页环境并打包项目，网页根据项目根目录是否有 `game.wasm` 选择执行路径。只加载可信项目。

| 项目内容 | 点击 Start 后的行为 |
| --- | --- |
| `.spx` 或 `.xgo` 源码及资源 | `Go.compileInWorker` 在临时 Worker 中加载编译宿主并调用 `ispx_build`。XGo 生成 Go，LLGo 编译、链接出动态 Wasm。Worker 退出后，轻量运行宿主载入结果。下次启动会重新编译 |
| 根目录有 `game.wasm` | 优先打包该模块，省略根目录脚本和编译器目录，保留资源。直接调用运行宿主的 `ispx_build` 和 `ispx_start`。不检查脚本时间戳，模块损坏或不兼容时报告错误 |

两条路径都通过 `ispx.Run` 和 `interp.Context.Run` 加载动态模块。游戏和运行宿主共享线性内存、函数表与 Go 运行时。编译 Worker 的堆单独分配。Godot 使用自己的 `engine.wasm`。

### 安装一次

准备 Go 1.27、LLVM、Emscripten 和与 LLGo 配套的 Binaryen。按 [LLGo 构建说明](https://github.com/go-wyvern/llgo/blob/dc67e50373152423b15cfa0791b374ccd3652849/benchmark/wasm/lli/README.md) 的 4.2、5.2、5.8 节构建相同提交的 CLI、WASI 静态库和 `llvm-wasm` 绑定。使用绝对路径设置 `LLGO_ROOT`，把 CLI 放入 PATH 或指定 `LLGO`。在 SPX 仓库根目录执行

```sh
export GOWORK=off
export LLGO_LLI_ARCHIVE="$LLGO_ROOT/benchmark/wasm/lli/build/liblli-compiler.a"
make setup-web MODE=normal
```

如果已有与当前 SPX 版本匹配的 `gdspxrt<version>_webnormal` 引擎目录，可用 `bash cmd/spx/install.sh --web --no-embed-runtime` 单独更新 CLI 和宿主。安装位置为 `$(go env GOPATH)/bin`。保留每个宿主自己的 JS 加载器，不能用 Go SDK 的 `wasm_exec.js` 替换。

- `ispx.wasm` 和 `ispx-wasm/wasm_exec.js` 是运行宿主，导出后加载器名为 `go.wasm.exec.js`。
- `ispx-wasm/compiler/` 包含另一对 `ispx.wasm` 和 `wasm_exec.js`，仅源码项目需要。由 `cmd/ispx/build.sh --split` 利用同一组宿主包构建。
- `ispx/` 提供网页桥接脚本和运行页面。命令行程序内嵌通用 Web 调试界面。

### 运行与发布

```sh
cd /path/to/project
spx runweb
```

点击 Start。页面显示实际经过的阶段和相邻步骤耗时，预热单独计时。启动用时截至 `startGame` 返回。编译时点击 Stop 可取消。项目文件改变后重新执行 `spx runweb` 以更新 `game.zip`。用 `spx stopweb` 停止服务。

若需在桌面端生成模块，先确认项目中没有需要保留的同名文件，再从 SPX 仓库根目录执行

```sh
project=/absolute/path/to/project
go -C cmd/ispx run . -host "$(go env GOPATH)/bin/ispx.wasm" \
    -o "$project/game.wasm" "$project"
spx runweb -path "$project"
```

`spx exportweb -path "$project"` 生成 `project/.builds/web/`。部署时保留导出目录结构，启用 COOP 和 COEP 并以 `application/wasm` 提供 Wasm。回到编辑模式前，先把 `game.wasm` 移出项目根目录。升级运行时或宿主包之后应重新编译模块。该流程只针对普通 Web，`runwebworker` 是另一种引擎运行模式。

## 自定义嵌入的单宿主模式

如需在同一宿主内同步编译和执行，或加载 `game.ll`，仍可按下列方式构建带解释器的完整宿主。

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
