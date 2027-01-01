# Sub2API v1.5.27

## 首页和登录注册

- 首页突出获取 API Key，三个产品入口集中到下一屏。登录、注册优先展示邮箱表单，已启用的第三方入口并排展示。
- 保留星空、旋转地球与模型轨道，移除地球旁的播放和暂停按钮。支持拖动、触控和方向键操作，聚焦地球后可按空格暂停或继续旋转。
- 优化登录和注册后的站内跳转，保留用户原本要访问的页面。

## 加载和兼容性

- 初始页面内嵌地球首帧，在下载主样式与脚本期间显示动画。关键操作就绪后即可使用，3D 纹理延后加载，三个页面复用地球资源。
- 增加慢切页提示、加载失败重试和静态地球回退。减少动态效果或节省流量时默认展示静态地球。
- 未修改数据库迁移和生产代理配置。渠道记录沿用 v1.5.26 中的历史验证，本次未发起付费模型调用。

## English summary

Sub2API v1.5.27 simplifies the homepage and email-first authentication flows.
A lightweight Earth preview appears while the application loads and transitions
to an interactive globe without visible playback controls. Slow navigation and
asset failures now have dedicated feedback. The database migration inventory
is unchanged from v1.5.26.
