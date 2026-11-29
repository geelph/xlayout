# xsnow

基于 [Wails v3](https://v3.wails.io/) 的桌面工具集，前端使用
[soybean-admin-naive-ui](https://github.com/soybeanjs/soybean-admin-naive-ui)（Vue 3 + Naive UI）。

## 特性

- 无边框主窗口 + 自定义标题栏：拖动、双击最大化、置顶、最小化、最大化/还原、关闭
- 窗口状态记忆：重启后回到上次的尺寸、位置与最大化状态（跨显示器丢失坐标时自动回退到主屏）
- 单实例运行：重复启动只唤起已在运行的窗口
- 图标资源默认离线，无网络也能正常渲染
- 内容区独立滚动，标题栏与页面头部固定

## 环境要求

- Go 1.26+
- Node.js + pnpm（前端是 pnpm workspace）
- Wails CLI v3：`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- Windows 构建需要 WebView2 Runtime（Win10/11 通常已内置）

## 开发

```bash
wails3 dev          # 热重载开发
wails3 build        # 生产构建，产物在 bin/
wails3 task         # 查看全部任务
```

前端单独检查：

```bash
cd frontend
pnpm install
pnpm typecheck
```

## 目录结构

```
main.go        入口（嵌入前端产物，必须留在模块根）
internal/      私有实现：app 装配 / service 后端能力 / desktop 原生桌面行为
build/         构建期资源与应用元数据（config.yml）
frontend/      SoybeanAdmin 前端
docs/          架构与决策文档
```

完整目录地图、分层依赖方向，以及相对 [golang-standards/project-layout](https://github.com/golang-standards/project-layout)
的取舍理由见 [docs/architecture.md](docs/architecture.md)。

## 贡献约定

新增或调整功能前请先阅读 [AGENTS.md](AGENTS.md)：代码放置规则、Wails 硬约束（嵌入路径、
`build/config.yml`、生成绑定）与提交前验证清单都在那里。
