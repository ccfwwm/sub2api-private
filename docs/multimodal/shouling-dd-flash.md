# 首领 AI DD Flash 生产接入

生产分组 #66「图片音频视频分组」通过账号 #2355 和 `https://shoulingai.eu.cc` 转发。两款模型均在生产模型目录中确认。分组费率为 1，渠道按公开模型名计费，每次成功结算 6 个余额单位。生产账本的货币字段为 `USD`，站内这次核对的微信和支付宝余额充值均按 1 元到账 1 个余额单位。

| 公开模型 | 上游模型 |
| --- | --- |
| `Seedance-2.5-720p` | `shouling2.5-flash-dd-720p` |
| `Seedance-2.5-1080p` | `shouling2.5-flash-dd-1080p` |

## 协议

[视频 · 首领 AI · DD Flash 素材数组（R2）](./video-shouling-dd-flash-url-r2.json) 的配置 ID 为 `video-shouling-dd-flash-url-r2`，生产使用版本 3。

- 统一提交、查询和下载分别使用 `POST /v1/videos`、`GET /v1/videos/{id}` 和 `GET /v1/videos/{id}/content`。
- 720p 支持 5–30 整秒，1080p 支持 4–30 整秒。本站配置的缺省时长为 5 秒。每个请求只传一个时长字段。需要指定比例时传 `aspect_ratio`，例如 `16:9`。生产转发接口使用 `images`、`videos` 和 `audios` 素材数组。分辨率可以省略，由模型决定。接口实测拒绝文档示例里的 `size` 和 `input_reference` 字段。[首领 AI 文档](https://shoulingai.du4s.com/docs#video:shouling2.5-flash-dd-720p)
- 参考图片支持公网 HTTPS URL、Data URL 和带 `mime_type` 的 `b64_json` 对象。Multipart 上传使用 `images` 文件字段。公网链接原样转发，内联素材和文件使用 Sub2API 的「异步生图对象存储」写入 R2，再向上游发送公开 HTTPS URL。

```json
{
  "model": "Seedance-2.5-720p",
  "prompt": "缓慢推进镜头，保持参考图主体居中。",
  "seconds": 5,
  "images": ["https://example.com/reference.png"]
}
```

## 模板命名与归档

在用模板显示名统一为「媒体类型 · 上游或通用 · 协议特征」。新配置 ID 用小写、连字符分隔，依次写媒体类型、上游、协议特征。示例中的 `url-r2` 表示出站使用 URL 且配置了 R2 转换。现有配置 ID 和绑定继续引用原值。

生产归档了三个历史验收模板及其已删除分组 #67 的三条绑定，以及两条无在用引用的 Omni 草稿模板。归档前核对了账号、绑定、能力、监控和进行中任务的引用。历史版本与任务快照可追溯。

## 生产验收记录

| 用例 | 结果 | Sub2API 任务 |
| --- | --- | --- |
| 720p，公开图片链接 | 完成并下载。MP4/H.264，1280×720，5.056 秒，结算 6 | `mt_dc5c8c60-9631-45f0-a114-182977c07e95` |
| 1080p，文生视频 | 完成并下载。MP4/H.264，1920×1080，5.062 秒，结算 6 | `mt_91cdbd36-a603-4fd8-96be-d91373066b79` |
| 720p，Data URL | 转存 R2 后生成并下载。MP4/H.264，1280×720，5.056 秒，结算 6 | `mt_416e410d-3b97-4f7a-8e13-371e2034928f` |
| 720p，裸 Base64（`b64_json` + `mime_type`） | 转存 R2 后生成并下载。MP4/H.264，1280×720，5.056 秒，结算 6 | `mt_253f845e-7317-42e1-8ad6-43b4db753a2b` |
| 720p，multipart 文件 | 转存 R2 后生成并下载。MP4/H.264，1280×720，5.056 秒，结算 6 | `mt_438a8a07-3bf6-4d53-a490-58f885803a6b` |

2026-12-09 通过生产账号 #2355 使用模板版本 3 复测了三种内联和上传输入。素材写入专用异步生图桶 `jpimage` 的 `submedia/materials/image/` 路径。三个对象均可从 `imgcdn.aicodeme.cn` 直接读取，HTTP 200，内容的 SHA-256 与各自的输入一致。任务快照记录的发送地址匹配对应的公开 R2 URL，三个任务均由首领受理并完成。

当前模板版本的公开链接、Data URL、裸 Base64 对象和 multipart 请求构建均通过 Go 测试。现有 Omni 用户的历史任务仍可读取，当前报价金额和价格版本与已完成的历史任务一致。
