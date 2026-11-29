# xsnow 开发约定

本文件是 xsnow 的长期约束。后续优化应用、新增功能都必须遵循这里的目录规则与验证清单；
如确需偏离，先在本文件说明理由再动手。

结构基准：[golang-standards/project-layout](https://github.com/golang-standards/project-layout)
与 Wails v3 桌面应用实例（参考 [DevXDojo/MrRSS](https://github.com/DevXDojo/MrRSS)）。
目录职责与取舍理由见 [docs/architecture.md](docs/architecture.md)。

## 1. 代码放置规则

| 新增内容 | 放置位置 | 说明 |
| --- | --- | --- |
| 暴露给前端的后端能力 | `internal/service/<domain>.go` | 一个领域一个 struct，方法即 API；在 `internal/app/app.go` 的 `Services` 中注册 |
| 桌面窗口/系统集成（几何、置顶、单实例、托盘等） | `internal/desktop/<capability>.go` | 与 UI 无关的原生行为都在这里，`windowstate` 是当前唯一的例子 |
| 应用装配（Options、窗口创建、生命周期、事件发射） | `internal/app/app.go` | 只做组装，不写业务逻辑 |
| 配置读写 | `internal/config/` | 尚未创建；出现真实配置项时再建，不要提前放空包 |
| 通用工具函数 | `internal/pkg/<name>/` 或直接放在使用它的包内 | 只有两个以上包共用时才抽工具包 |
| 入口 | `main.go`（模块根，唯一入口文件） | 只允许 `//go:embed` 与调用 `app.Run()` |
| 前端页面/组件 | `frontend/src/**` | 遵循 SoybeanAdmin 既有分层，见第 3 节 |
| 构建期资源（图标、打包脚本、平台清单） | `build/**` | 由 Wails CLI 约定，路径不可改 |
| 文档 | `docs/**` | 架构、决策、发布说明 |
| 脚本 | `scripts/**` | 尚未创建；出现仓库维护脚本时再建 |

`internal/` 内的包名一律小写、不加下划线；文件名用 `snake_case.go`。

## 2. Wails 硬约束（改动前必读）

- `//go:embed all:frontend/dist` 必须留在模块根的 `main` 包：`go:embed` 不能引用 `..`，
  因此**不要**把入口移进 `cmd/xsnow/`。若将来确实需要 `cmd/`，改为引入独立 assets 包承载嵌入文件。
- `build/config.yml` 与 `Taskfile.yml` + `build/<os>/Taskfile.yml` 的路径由 Wails CLI 约定，
  `wails3 dev/build/task` 依赖它们，不要移动或重命名。
- `frontend/bindings/` 是生成物（已 gitignore），不要手工编辑；改了 Go 侧 service 或事件后运行
  `wails3 generate bindings -clean=true -ts -i` 重新生成。
- 应用元数据的唯一来源是 `build/config.yml` 的 `info` 段；改完执行
  `wails3 task common:update:build-assets` 同步 `build/windows/info.json` 等平台资产。
- 单实例标识 `cn.xsnow.toolset` 同时用作 `productIdentifier`，两处必须保持一致；
  修改它等于改变用户机器上的互斥体名，需同步更新文档。

## 3. 前端约定

- 框架为 soybean-admin-naive-ui（pnpm workspace，`frontend/packages/*`），布局根必须保持
  完整的高度链：`NConfigProvider` 上的 `class="h-full"` 不能去掉，否则文档级滚动条会顶替内容区滚动，
  无边框标题栏会跟着页面一起滚。
- **图标默认离线**：新增图标名要能被离线生成器扫到（`frontend/build/plugins/offline-icons.ts` 扫描
  `src/**` 中出现的图标名），产物落在 `frontend/src/assets/iconify-offline.ts`，由 `src/plugins/iconify.ts` 注册。
  不要引入需要联网的图标加载方式。
- i18n 新增文案需三处同步：`frontend/src/locales/langs/zh-cn.ts`、`en-us.ts`、
  以及 `frontend/src/typings/app.d.ts` 里的 `App.I18n.Schema`，缺类型定义会导致 typecheck 失败。
- 自动导入：`src/components/**` 下的组件可直接在模板中使用（如 `<WindowTitlebar />`），不要手工 import。
- UnoCSS 快捷方式在 `packages/uno-preset/src/index.ts`，`flex-1-hidden = flex-1 overflow-hidden`。
- **没有认证**：本地单人使用，登录模块已删除（见 `docs/architecture.md` 第 4 节「无认证」）。不要重新引入
  token / userInfo / roles，也不要用“隐藏入口”当作访问控制；新增页面直接放 `src/views/**`，
  路由在首次导航后无条件注册。

## 4. 命令

```bash
wails3 dev                 # 开发模式（热重载）
wails3 build               # 生产构建，产物在 bin/
wails3 task                # 全部可用任务
cd frontend && pnpm typecheck   # 前端类型检查
go vet ./...               # Go 静态检查
```

## 5. 提交前验证清单

1. `go vet ./...` 无输出。
2. `cd frontend && pnpm typecheck` 通过。
3. `wails3 build` 成功。
4. 启动 `bin/xsnow.exe` 冒烟：窗口渲染、自定义标题栏四个按钮（置顶/最小化/最大化/关闭）、
   标题栏拖动、边缘缩放、内容区滚动时标题栏不动、重复启动只有一个进程。
5. 涉及窗口行为时，检查 `%APPDATA%\xsnow\window.json` 是否按预期写入。
6. 结构性变更需同步更新 `docs/architecture.md` 与本文件的放置规则。
