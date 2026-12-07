# Gemini Omni Flash Base64 输入实测与模板修复

验证日期：2026-11-04，北京时间。上游为 `https://video.zhubo.asia`，模型为 `gemini-omni-flash`。所有测试使用生成的 512 × 512 PNG 图形，视频请求为 3 秒、720p；记录不包含测试 Key。

## 生产修改

- 账号：`2195`（灵序-ai），分组 `66`。
- 模板：`omni-bas64-视频组`，ID `custom-f97e621a-5f47-40ff-ac38-5a88c47e255b`，当前版本 `1`。
- 通过管理接口 `POST /api/v1/admin/media/templates/current`，携带原配置和预期版本完成冲突校验后保存。
- 图片映射由 `shape=data_mime, encoding=base64` 改为 `shape=string, encoding=data_url`，目标字段均为 `images`。
- 视频、音频、时长、比例、查询及成品接口配置保持原值。已受理任务使用其原有快照。

修改前实际发送：

```json
{"images":[{"data":"<裸 Base64>","mime_type":"image/png"}]}
```

上游返回 HTTP 400：`素材必须为有效 URL 或 Base64 数组`。生产任务 `mt_fef8e0e8-79be-4b52-acfd-384581742f57` 的提交回执也保存了此格式和错误。

修改后实际发送：

```json
{"images":["data:image/png;base64,<Base64>"]}
```

多图保持输入顺序，每张图分别转换；裸 Base64 自动从图片内容识别 MIME 并补齐 Data URL 前缀。

## 上游直接实测

| 入参 | HTTP | 最终结果 |
|---|---:|---|
| `images: "<裸 Base64>"` | 500 | 拒绝，提示仅支持图片数据、本站上传地址或 HTTPS 图片地址 |
| `images: "data:image/png;base64,..."` | 200 | completed，MP4 完整解码通过 |
| `images: ["<裸 Base64>"]` | 500 | 同上，拒绝 |
| `images: ["data:image/png;base64,..."]` | 200 | 首次上游生成超时并退款；补测 completed，MP4 完整解码通过 |
| `images: ["<裸 Base64 1>", "<裸 Base64 2>"]` | 500 | 同上，拒绝 |
| `images: ["data:image/png;base64,...", "data:image/png;base64,..."]` | 200 | completed，MP4 完整解码通过 |
| `images: [{"url":"data:image/png;base64,..."}]` | 400 | 拒绝，素材必须为有效 URL 或 Base64 数组 |
| `images: [{"b64_json":"...","mime_type":"image/png"}]` | 400 | 同上，拒绝 |
| `images: [{"data":"...","mime_type":"image/png"}]` | 400 | 同上，拒绝；与原模板一致 |
| `image_urls: ["data:image/png;base64,..."]` | 200 | completed，MP4 完整解码通过 |

共 10 个格式用例及 1 次生成超时后的补测。成功成品均为 H.264/AAC、1280 × 720，时长约 3.029333 秒。分别执行 ffprobe 和 ffmpeg 完整解码，验证内容接口返回真实视频。

## Sub2API 实际链路

六种输入先通过免费模板预览：单图裸 Base64 数组、单图 Data URL 数组、双图裸 Base64 数组、双图 Data URL 数组、`b64_json` 对象数组、`url` 对象数组。相同图片的不同编码包装生成相同上游请求哈希。

通过现有管理员测试 Key ID `2231` 调用 Sub2API 的 `/v1/videos`。使用有效预览得出的 `public_profile_id` 固定目标能力；任务记录确认实际账号为 `2195`。

| 输入 | 成功任务 | 实际提交校验 |
|---|---|---|
| `images: ["<裸 Base64>"]` | `mt_da44514c-1414-455a-9a62-ebb7a31d18b5` | Data URL 字符串数组，请求哈希匹配 |
| `images: ["<裸 Base64 1>","<裸 Base64 2>"]` | `mt_2cb657bd-2751-4253-b8f6-b1fcc312c5a4` | 双图 Data URL 字符串数组，请求哈希匹配 |
| `images: [{"b64_json":"...","mime_type":"image/png"}]` | `mt_0a61d819-b974-483e-a840-4ee94496f682` | Data URL 字符串数组，请求哈希匹配 |

这三个任务均 completed、计费 settled，成品通过 Sub2API 的 `/v1/videos/{id}/content` 下载，并通过 ffprobe 检查和 ffmpeg 完整解码。

首次两个裸 Base64 用例分别遇到上游 `Generation timed out` 和 `Upstream is temporarily unavailable`，预扣款均已释放；各补测一次成功。两次失败的实际请求哈希也与预期 Data URL 字符串数组完全相同。上游仍可能出现生成服务故障，格式修复不能保证每次生成都成功。

## 调用示例

Sub2API 统一接口使用 `images` 数组，单图也放在长度为 1 的数组中。以下两种写法均经过验证：

```json
{
  "model": "gemini-omni-flash",
  "prompt": "A quiet valley",
  "seconds": 3,
  "images": ["<图片的裸 Base64>"]
}
```

```json
{
  "model": "gemini-omni-flash",
  "prompt": "A quiet valley",
  "seconds": 3,
  "images": [
    {"b64_json": "<第一张图片的 Base64>", "mime_type": "image/png"},
    {"b64_json": "<第二张图片的 Base64>", "mime_type": "image/png"}
  ]
}
```

每次主动创建新任务使用新的 `Idempotency-Key`，同一次提交的网络重试复用原键。

原配置、修改后配置、格式测试回执、请求哈希及成品验证记录保存在生产服务器 `/root/sub2api-omni-base64-tests-20261104/`。没有修改应用代码、构建镜像或重启服务。

## 追加：错误 Base64 是否被忽略

2026-11-04 01:46，北京时间，对同一上游 `https://video.zhubo.asia` 和模型 `gemini-omni-flash` 使用原测试 Key 补测。分别给 `images`、`image_urls` 传入四种错误图片输入，共 8 个负向用例：

| 错误形式 | `images` | `image_urls` |
|---|---|---|
| 数组内的 Data URL 含非法 Base64 字符 | HTTP 500，`参考图 1 无法读取：图片数据格式不正确` | 相同，拒绝 |
| Base64 语法正确，但解码内容为普通文本 | HTTP 500，`Input buffer contains unsupported image format` | 相同，拒绝 |
| Base64 语法正确，但 PNG 内容被截断 | HTTP 500，`pngload_buffer: end of stream` | 相同，拒绝 |
| 单个 Data URL 字符串含非法 Base64 字符 | HTTP 500，`参考图 1 无法读取：图片数据格式不正确` | 相同，拒绝 |

8 个用例均明确拒绝，未返回成功受理的任务响应。这证明两个字段都触发图片读取与解码校验，本次未出现 FoxRouter 那种无效图片字段仍能完成生成的行为。这个结论只证明字段被读取和校验，不量化生成模型对参考图的还原程度。

另提交一张有效 PNG Data URL 数组作正常对照，获得任务 `task_req_bcdbc11d709435fa06f61a4d9cfbc2bf`。输入通过校验，但最终因该上游候选线路返回 `insufficient_user_quota`、剩余额度为零而失败；查询回执为 `status=failed`、`billing_status=refunded`。因此本次正常对照没有生成成品；前文成功成品为更早的独立实测结果。

当前生产模板已重新读取，仍将图片映射到 `images`，使用 Data URL 字符串数组。本次仅补测，没有修改生产配置。脱敏提交回执、最终查询及模板核对结果见同目录 `zhubo-invalid-base64-20261104-evidence.json`；服务器证据目录为 `/root/sub2api-zhubo-invalid-base64-tests-20261104/`。
