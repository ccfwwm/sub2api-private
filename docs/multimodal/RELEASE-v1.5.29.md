# Sub2API v1.5.29

## 首页导航与产品入口

- 桌面和手机首页均提供控制台、模型列表、产品和文档入口。访客进入控制台时会先登录，已登录用户按账号角色进入对应控制台。模型列表继续遵循站点的开放设置。
- 顶部登录按钮改为实色，登录后提供「我的密钥」快捷入口。首屏主操作仍为「获取 API Key」。
- Coding 排在产品导航和展示区首位，可切换查看 Codex、Claude Code 和 ZeroWall Science 的调用示例。示例在本地展示，不发送模型请求。
- 修正直接打开产品锚点时固定导航遮挡内容的问题。词元创意坊、词元PPT 和 ZeroWall Science 保留各自的展示区。

## 地球与星空

- 放大居中的地球和模型图标，更新星空背景、云层光照和轨道运动。球面的示意连线随地球旋转，也支持拖动和方向键操作。
- 按屏幕尺寸加载背景。首屏优先展示导航、密钥入口和地球预览，再启动 3D 渲染。保留省流量、减少动态效果和静态回退模式，不显示播放按钮。

本次仅调整前端与发布信息，未变更网关、异步媒体任务或数据库迁移。渠道案例沿用 v1.5.28 收录的历史记录，未发起新的付费调用。

## English summary

Restores dashboard and model navigation, improves sign-in visibility and places
Coding first with interactive examples for Codex, Claude Code and ZeroWall Science.
The larger globe uses responsive artwork, new orbital effects and a static fallback.
No changes to database migrations or asynchronous media processing.
