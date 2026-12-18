# 用 LLGo 在浏览器运行 SPX

## 5.11 · 普通 Web 模式

`spx runweb` 和 `spx exportweb` 使用 [带编译进度回调的 LLGo 5.10](https://github.com/go-wyvern/llgo/commit/d4eef46d2455f24bc430c63bcdda1e66ad340252)。CLI 创建网页环境并打包项目，网页根据项目根目录是否有 `game.wasm` 选择执行路径。只加载可信项目。

| 项目内容 | 点击 Start 后的行为 |
| --- | --- |
| `.spx` 或 `.xgo` 源码及资源 | 首次启动时，`Go.compileInWorker` 在临时 Worker 中加载编译宿主并调用 `ispx_build`。XGo 生成 Go，LLGo 编译、链接出动态 Wasm。Worker 退出后，轻量运行宿主载入结果。同一页面再次启动时可以复用模块 |
| 根目录有 `game.wasm` | 优先打包该模块，省略根目录脚本和编译器目录，保留资源。直接调用运行宿主的 `ispx_build` 和 `ispx_start`。不检查脚本时间戳，模块损坏或不兼容时报告错误 |

两条路径都通过 `ispx.Run` 和 `interp.Context.Run` 加载动态模块。游戏和运行宿主共享线性内存、函数表与 Go 运行时。编译 Worker 的堆单独分配。Godot 使用自己的 `engine.wasm`。

### Stop 后再次 Start

启动成功后，页面在内存中保留最近一个 `game.zip` 的解压结果和 `game.wasm`。Stop 会停止这次游戏。再次 Start 时，`runweb` 服务用压缩包内容的 SHA-256 作为 ETag。内容未变时，服务返回 HTTP 304，页面显示“game.zip · 缓存命中”，跳过下载包体、解压和编译。宿主用相同模块重新启动游戏。静态服务器没有提供 ETag 时，页面会重新下载压缩包，逐字节比对后决定是否复用。

更换项目地址或压缩包内容会使缓存失效，单独更新资源也会触发重新加载。取消编译或启动失败时不会保存本次结果。刷新或关闭页面会清空缓存，项目目录和磁盘上的 `game.zip` 保持原样。升级 CLI 时同步更新 `ispx/game.js` 和 `ispx/runner.html`，以便页面取得编译结果。

### 启动流程与计时

普通 Web 运行页把 Start 作为计时起点。编译宿主通过 `Go.compileInWorker({onProgress})` 报告实际完成的阶段。时间戳来自 Worker 的单调时钟，页面对齐两边的时间原点，按相邻节点的时间差画箭头。编译前可见的引擎、运行宿主预热时间单独统计。

| 步骤 | 结束点 | 计入的工作 |
| --- | --- | --- |
| 1. 加载游戏 | Worker 的 `ready` | 获取、解压 `game.zip`，准备项目资源，启动临时编译 Worker，直到即将调用 `ispx_build` |
| 2. XGo → Go | `go` | `ispx.BuildFS` 读取项目，XGo 生成 Go 源码，LLGo 初步校验主包入口 |
| 3. Go → Go SSA | `ssa` | `CheckPackage` 解析和检查类型，`BuildSSA` 构建 Go 的静态单赋值表示 |
| 4. Go SSA → LLVM IR | `ir` | `jsnative.Lower` 生成 LLVM IR，处理调用约定、类型与宿主符号 |
| 5. LLVM IR → game.wasm | `compileInWorker` 成功返回 | LLVM 优化、Wasm 目标代码生成、LLD 链接、Asyncify 挂起支持、模块交接和终止 Worker |
| 6. 运行游戏 | `startGame` 返回 | 运行宿主接收模块与资源，调用 `ispx_start` 启动游戏。游戏脚本异步执行，首次脚本更新和画面显示可能更晚 |

页面保留六个步骤。项目根目录已有 `game.wasm` 或命中模块缓存时，第 2 至 5 步显示跳过图标，不计入耗时。此时第 1 步计到运行宿主装载项目完成，整个过程不会启动编译 Worker。旧加载器缺少阶段时间戳时，页面合并显示编译耗时。

### 谁运行 game.wasm

`ispx.Run` 调用 `interp.Context.Run`。它根据模块内容选择执行路径。对动态 Wasm 模块，`runJSModule` 调用 `StartModule`，LLGo 加载器用 `WebAssembly.Module` 和 `WebAssembly.Instance` 建立游戏实例，解析宿主导入并应用重定位。LLGo 通过共享函数表调用 `main.init` 与 `main.main`。LLVM 负责生成 Wasm，浏览器负责执行，例如 [Chrome 的 V8 编译流程](https://v8.dev/docs/wasm-compilation-pipeline)。同一套预编译宿主向脚本提供 SPX 方法、运行时和 GC。游戏模块需要匹配的宿主，无法作为独立网页启动。

`cmd/ispx` 使用 `interp.JIT`，普通 `runweb` 的轻量运行宿主只执行动态模块。需要 LLVM 解释器时，使用下文的完整宿主并传入兼容的 LLVM IR 文本或 bitcode。`interp.Interpreter` 让 `Compile` 产生可解释的 IR，`Run` 按产物内容选执行路径。动态模块加载失败时直接报错。

### 哪些内容已经预编译

安装时 `build.sh --split` 将 SPX 等固定包编入宿主，使用 `llihost` 生成注册代码，并通过 `wasmimports` 把类型信息打包为 `imports.zip`，嵌入编译宿主。每次启动的 Worker 从现成元数据恢复导入包。Go SSA 只为游戏主包构建函数体，游戏特有的方法包装和类型适配仍需生成。运行时动态链接既有宿主实现。

- 修改脚本后，移出根目录的 `game.wasm` 再运行 `spx runweb`。压缩包内容变化后，下次 Start 会重新编译游戏。
- 只替换图片、音频等不改变生成代码的资源时，可以保留匹配的 `game.wasm` 并重新打包资源。修改参与编译的配置、宿主依赖或工具链时要重新生成模块。
- 项目根目录的 `game.wasm` 始终优先，哪怕源码更新也不会自动失效。

### 安装一次

从旧版升级时需用上述 LLGo 提交重新构建 LLGo CLI，再更新 SPX CLI、运行宿主、编译宿主及各自的 JS 加载器。只替换 `spx` 命令会继续使用已安装的旧宿主，页面可能只显示整段编译耗时。

准备 Go 1.27、LLVM、Emscripten 和与 LLGo 配套的 Binaryen。按 [LLGo 构建说明](https://github.com/go-wyvern/llgo/blob/d4eef46d2455f24bc430c63bcdda1e66ad340252/benchmark/wasm/lli/README.md) 的 4.2、5.2、5.8 节构建相同提交的 CLI、WASI 静态库和 `llvm-wasm` 绑定。使用绝对路径设置 `LLGO_ROOT`，把 CLI 放入 PATH 或指定 `LLGO`。在 SPX 仓库根目录执行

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
