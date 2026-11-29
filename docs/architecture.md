# xsnow 架构与目录结构

本文描述当前结构、依赖方向，以及相对 [golang-standards/project-layout](https://github.com/golang-standards/project-layout)
的取舍理由。日常开发的放置规则与验证清单见根目录 [AGENTS.md](../AGENTS.md)。

## 1. 目录地图

```
xsnow/
├── main.go                  # 唯一入口：嵌入前端产物 + 调用 internal/app.Run
├── go.mod                   # module github.com/geelph/xsnow
├── Taskfile.yml             # Wails 任务入口，按 GOOS 分发到 build/<os>/Taskfile.yml
├── AGENTS.md                # 开发约定（放置规则 / 硬约束 / 验证清单）
├── docs/
│   └── architecture.md      # 本文
├── internal/
│   ├── app/                 # 应用装配：Options、服务注册、窗口创建、生命周期、事件发射
│   ├── service/             # 暴露给前端的后端能力（Wails bindings 的来源）
│   └── desktop/             # 与 UI 无关的原生桌面行为；windowstate.go = 窗口几何持久化（%APPDATA%/xsnow/window.json）
├── build/                   # 构建期资源（Wails CLI 约定目录，路径不可改）
│   ├── config.yml           # 应用元数据唯一来源（info 段）
│   ├── Taskfile.yml         # 公共任务：前端依赖、绑定生成、图标生成等
│   ├── windows/ darwin/ linux/ ios/ android/ docker/
│   └── appicon.png
├── frontend/                # soybean-admin-naive-ui（pnpm workspace）
│   ├── src/
│   │   ├── App.vue          # 标题栏 + RouterView 的根布局（高度链见第 4 节）
│   │   ├── components/      # 自动导入组件；common/window-titlebar.vue 为自定义标题栏
│   │   ├── layouts/ views/ store/ service/ router/ locales/ typings/ ...
│   │   └── assets/iconify-offline.ts   # 离线图标产物（生成）
│   ├── build/plugins/offline-icons.ts  # 离线图标生成插件
│   ├── bindings/            # 生成物，已 gitignore
│   └── dist/                # 前端构建产物，被 main.go 嵌入，已 gitignore
└── bin/                     # 可执行产物，已 gitignore
```

## 2. 依赖方向

```
main.go  →  internal/app  →  internal/service
                          →  internal/desktop
                          →  github.com/wailsapp/wails/v3/pkg/application

frontend/src  →  frontend/bindings（由 internal/service 生成）
             ↘  @wailsio/runtime（Window / Events，直接驱动窗口行为）
```

- `internal/*` 之间不互相回调 `internal/app`：装配层依赖能力层，能力层只依赖 Wails 与标准库。
- 前端不通过 HTTP 访问 Go 侧，而是走 Wails 绑定与事件；`frontend/bindings` 只是类型化包装。

## 3. 与 project-layout 的对应关系

| 规范目录 | 本项目 | 说明 |
| --- | --- | --- |
| `/cmd` | **未采用** | `//go:embed all:frontend/dist` 无法引用 `..`，入口必须留在模块根，否则嵌入失败。MrRSS 同样把 `main.go` 放在根 |
| `/internal` | `internal/` | 私有实现，禁止外部导入 |
| `/pkg` | **未采用** | 目前没有需要对外发布的库；出现时再建 |
| `/configs` | **未采用** | 运行时配置尚未引入；构建配置由 Wails 固定在 `build/config.yml` |
| `/build` | `build/` | 与规范含义一致：打包、图标、平台清单与构建脚本 |
| `/scripts` | **未采用** | 暂无仓库维护脚本，避免空目录 |
| `/docs` | `docs/` | 架构与决策文档 |
| `/test` | **未采用** | 测试目前与包同目录（`*_test.go`）；集成测试出现时再建 |
| `/web` | `frontend/` | Wails 约定目录名，承担规范中 `/web` 的角色 |
| `/api` | **未采用** | 桌面应用无对外 HTTP 服务面 |

原则：只在有真实内容时创建规范目录，宁可延后也不放空壳；偏离规范的地方必须在本文记录理由。

## 4. 桌面集成现状

**无边框窗口 + 自定义标题栏**（`frontend/src/components/common/window-titlebar.vue`）
- 36px 顶部条：logo + 标题 + 置顶/最小化/最大化/关闭；仅当 `Window.IsMaximised()` 探测成功才渲染，
  纯浏览器环境不显示。
- 拖动依赖 CSS 自定义属性 `--wails-draggable`：可拖区声明 `drag`，按钮等交互元素必须显式声明 `no-drag`
  （该属性会继承）。双击最大化在前端实现（Wails 的 `wails:drag:doubleclick` 只在 macOS 触发）。
- `Window.SetResizable(true)` 必须在挂载时再调一次：Wails 在创建窗口阶段就设置了该标志，
  此时前端 runtime 尚未加载，边缘缩放的 JS 处理器不会生效。

**滚动边界**
- 高度链：`html/body/#app` 100% → `NConfigProvider` 的 `class="h-full"` → `div.h-full.flex-col`
  → 标题栏 36px + `div.flex-1-hidden`（`flex-1 overflow-hidden`）→ AdminLayout → `main#__SCROLL_EL_ID__`。
- 任一环丢失高度约束都会退化成文档级滚动：标题栏会随页面滚动，且文档滚动条会贯穿整个窗口。

**窗口状态记忆**（`internal/desktop/windowstate.go`）
- 落盘位置 `os.UserConfigDir()/xsnow/window.json`；移动/缩放 400ms 去抖，关闭时强制写入。
- 最大化状态由 `WindowMaximise/WindowUnMaximise` 事件跟踪，因为窗口在关闭过程中会被系统还原一次。
- 恢复时若保存的坐标已不在任何显示器工作区内，回退到主屏左上角 +40px。

**单实例**
- `application.Options.SingleInstance`，`UniqueID = cn.xsnow.toolset`（与 `build/config.yml` 的
  `productIdentifier` 保持一致）。第二个实例通知完第一个实例后自行退出；第一个实例把窗口 Show + Focus。

**无认证**
- 面向本地单人使用，上游的登录模块已整体删除：`views/_builtin/login`、`store/modules/auth`、
  `hooks/business/{auth,captcha}.ts`、`service/api/`、右上角 `user-avatar.vue`、`SetupStoreId.Auth`
  以及 `token/refreshToken/lastLoginUserId` 存储键与 `VITE_AUTH_ROUTE_MODE`、`VITE_STATIC_SUPER_ROLE`、
  `VITE_SERVICE_{LOGOUT,MODAL_LOGOUT,EXPIRED_TOKEN}_CODES`。
- 路由全部来自 `src/views`，在首次导航后无条件注册；`router/guard/route.ts` 只做常量路由/视图路由的
  两段式初始化与 `meta.href` 外链处理，没有 token、roles 或登录重定向。route store 里的 “auth route”
  只是上游命名，指“导航后才注册的那批路由”。
- 请求层（`src/service/request`）保留但不注入 `Authorization`、不刷新 token、不再按登出码处理响应；
  它是将来访问 HTTP 服务的通道。新增能力请放 `src/service/api/<domain>.ts` 并在
  `src/service/api/index.ts` 汇总导出（该目录当前为空，随首个真实接口创建）。
- 需要访问控制的功能不能靠前端隐藏入口实现；前端没有可信赖的身份概念。

## 5. 已知取舍

- 前端整体 vendored 了 soybean-admin-naive-ui 上游文件（含其 README/LICENSE/CHANGELOG），保留以维持许可署名。
- `internal/service` 中的类型同时决定生成绑定的路径；重命名类型或包会改变前端导入路径，属于破坏性变更。
- 上边/左边 4px 缩放带在合成鼠标输入下锚点表现与右下角不一致，尚未在真实鼠标下确认。
