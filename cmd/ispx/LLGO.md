# 用 LLGo 在浏览器运行 SPX

`cmd/ispx` 有两个构建目标。桌面端把 XGo 源码交给 LLGo 编译，Web 端负责载入和执行同一格式的模块。两端都设置 `interp.TargetJSModule`。项目可复用同一个 `ispx.wasm`。

```go
// 桌面编译器初始化时将 ispx.wasm 读入 ctx.ModuleHost。
ir, err := ispx.Build(files)
if err != nil {
    return err
}
return os.WriteFile("game.llgo", ir, 0644)
```

```go
// 浏览器宿主初始化后，可直接执行已保存的模块。
code, err := ispx.Run(ir)
```

- `ispx.Init(ctx)` 在每个宿主里调用一次。宿主直接导入需要公开的 Go 包。LLGo 链接现有方法、变量和类型信息。添加包后要重编宿主。
- `Build` 将源码转换成 Go，再调用 `ctx.CompileIR`。生成的 `game.llgo` 是带 `dylink.0` 的可重定位 Wasm 模块。编译机器需要 Go 1.27、cgo、LLGo、LLVM、Emscripten 和支持 Asyncify 全局变量导入导出的 Binaryen。请使用 [go.mod](go.mod) 指定的 LLGo 提交和 runtime。使用本地编译器时让 `LLGO_ROOT` 指向相同提交。
- 网页的 `ispx_build` 使用 `BuildFS`，检测到项目根目录的 `game.llgo` 就直接读取。资源从原有文件系统加载。`ispx_start` 调用 `Run`，再进入 `ctx.RunIR`。脚本和宿主有两个 Wasm 实例，共享线性内存、函数表、GC 和协程调度器。Godot 的 `engine.wasm` 仍独立加载。
- 只运行可信项目。脚本能访问整个宿主内存。宿主或依赖变更后重新生成脚本模块。旧的 `LLGOWM01` 镜像需要重新编译。

## 本地构建

从 SPX 根目录执行，`SITE` 指向与当前 SPX 引擎兼容的普通 Web 导出副本。

```sh
export GOWORK=off
bash cmd/ispx/build.sh --base
project="$PWD/tutorial/02-Dragon"
bundle="$(mktemp -d)"
go -C cmd/ispx run . -o "$bundle/game.llgo" "$project"
cp -R "$project/assets" "$bundle/"
(cd "$bundle" && zip -qr game.zip game.llgo assets)
cp "$bundle/game.zip" cmd/ispx/ispx.wasm cmd/ispx/web/game.js "${SITE:?}/"
cp cmd/ispx/wasm_exec.js "$SITE/go.wasm.exec.js"
```

在启用 COOP 和 COEP 的本地站点打开游戏。用其他项目替换 `project` 后只需重新编译脚本和打包资源。普通 Web 入口使用 LLGo 生成的配套加载器。保持 `cmd/spx` 不变时，重新导出可能会覆盖它。

发布构建使用 `-pclntab=none` 和 `llgo.wasm.nocallers` 以降低循环内记录调用位置的开销。宿主的 `runtime.Caller` 和错误堆栈会缺少信息。调试时可以去掉 `llgo.wasm.nocallers` 并重新编译。

## 范围

浏览器只执行预编译项目。直接在浏览器里把源码编译为模块还需要可在 Web 环境运行的 XGo 包导入器、LLVM 代码生成和链接工具。没有远程编译服务，也不会回退到 ixgo。原生启动器的 `Init(nil)` 和 AI profile 尚未接入。普通 Web 的验证不覆盖 Worker、小游戏和小程序。根模块依赖跟随 dev，实际 Web 宿主依赖由本目录的子模块决定。
