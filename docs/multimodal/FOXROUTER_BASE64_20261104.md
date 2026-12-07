# FoxRouter Gemini Omni Flash Base64 实测与生产模板绑定

验证完成时间：2026-11-04 01:28，北京时间。接口为 `https://foxrouter.org/v1/videos`，模型为 `gemini-omni-flash`。

结论：本次实际有效的图片字段是 **`images` 字符串数组**，支持裸 Base64、带 MIME 的 Data URL、单图、多图及混合数组。附件中的 `image_urls` 与线上行为不一致：标量、对象乃至故意损坏的 Base64 都返回任务并生成成功，不能据此认定图片被使用。生产专用模板已改为向 `images` 发送 Data URL 字符串数组，并绑定 FoxRouter 视频账号 #2150。

## 测试范围与判定方法

- 上游直接测试使用本次用户提供的 Key；该 Key 与生产账号现有 Key 不同。
- 生产链路测试使用账号 #2150 原有上游凭据，以及现有管理员测试 Key ID 2231；没有替换生产 Key。
- 图片为两张不同颜色的 512 × 512 PNG，直接请求 3 秒、720p；生产统一接口请求 4 秒、720p。
- 直接提交 24 个格式用例。17 个返回任务，最终全部完成；其中 12 个使用 `image_urls`，其成功不能作为图片生效的证据。另 7 个用例被明确拒绝。
- 加入无效 Data URL 对照：`images` 返回 `invalid_reference_image`，而 `image_urls` 仍完成视频生成，说明不能仅用 HTTP 200 判断图片输入是否有效。
- 下载了五种有效 `images` 用例及两个 `image_urls` 对照成品，均通过 ffprobe 和 ffmpeg 完整解码。三次生产链路生成的成品另行通过统一内容接口下载验证。

最初四次请求被 Cloudflare 以 HTTP 403 / 1010 拦截，未返回任务。改用与生产 Go 客户端一致的 User-Agent 后完成以下测试；这些传输层拒绝不计入格式兼容结论。

## 24 个直接格式用例

表中每种输入分别使用 `images` 和 `image_urls` 提交，共 24 次。Base64 均表示同一批有效 PNG 数据，只有最后一行为故意损坏的数据。

| 值的形式 | `images` 实测 | `image_urls` 实测 |
|---|---|---|
| `"<裸 Base64>"` | HTTP 400：必须是字符串数组 | HTTP 200，最终 completed；疑似忽略字段 |
| `"data:image/png;base64,..."` | HTTP 400：必须是字符串数组 | HTTP 200，最终 completed；疑似忽略字段 |
| `["<裸 Base64>"]` | completed，完整解码通过 | HTTP 200，最终 completed；疑似忽略字段 |
| `["data:image/png;base64,..."]` | completed，完整解码通过 | completed，完整解码通过，但不能证明图片生效 |
| `["<裸 Base64 1>","<裸 Base64 2>"]` | completed，完整解码通过 | HTTP 200，最终 completed；疑似忽略字段 |
| `["data:...","data:..."]` | completed，完整解码通过 | HTTP 200，最终 completed；疑似忽略字段 |
| `["<裸 Base64>","data:..."]` | completed，完整解码通过 | HTTP 200，最终 completed；疑似忽略字段 |
| `[{"b64_json":"...","mime_type":"image/png"}]` | HTTP 400：数组元素必须是字符串 | HTTP 200，最终 completed；疑似忽略字段 |
| `[{"data":"...","mime_type":"image/png"}]` | HTTP 400：数组元素必须是字符串 | HTTP 200，最终 completed；疑似忽略字段 |
| `[{"url":"data:image/png;base64,..."}]` | HTTP 400：数组元素必须是字符串 | HTTP 200，最终 completed；疑似忽略字段 |
| `[{"type":"image_url","image_url":{"url":"data:..."}}]` | HTTP 400：数组元素必须是字符串 | HTTP 200，最终 completed；疑似忽略字段 |
| `["data:image/png;base64,definitely-not-valid"]` | HTTP 400：`invalid_reference_image` | completed，完整解码通过；无效数据未阻止生成 |

有效直接调用示例：

```json
{
  "model": "gemini-omni-flash",
  "prompt": "Reference shapes move gently. Static camera.",
  "duration": 3,
  "aspect_ratio": "16:9",
  "resolution": "720p",
  "images": [
    "data:image/png;base64,<第一张图片的 Base64>",
    "<第二张图片的裸 Base64>"
  ]
}
```

## 生产配置

- 账号：#2150，`X-【foxrouter-有视频】-绘图&视频分组`；分组：#66。
- 专用模板：`omni-foxbas64-视频组`，ID `custom-48b1d051-aa42-4048-a350-12d363a54fe6`，当前版本 1。
- 复用生产已有专用模板，修正图片映射，没有创建同名副本。
- 账号模型的 `template_ref` 已指向该专用模板。
- 分组绑定 `foxrouter-gemini-omni-flash-a2150-g66` 已发布版本 3，指向该专用模板。原绑定覆盖了账号模型配置，实际使用的是不允许图片的“标准字段”模板，因此只改账号模型引用不能解决问题。

专用模板图片规则修改前：

```json
{"kind":"image","target":"image_urls","shape":"string","encoding":"data_url"}
```

修改后：

```json
{"kind":"image","target":"images","shape":"string","encoding":"data_url","max_count":5}
```

统一时长 `seconds` 映射到 `duration`，`ratio` 映射到 `aspect_ratio`。裸 Base64 自动识别图片 MIME 并补齐 Data URL 前缀，多图保持输入顺序。5 张上限按附件设置，本次实际生成验证到 2 张。

通过管理 API 保存，模板使用原配置及预期版本做冲突检查，绑定使用预期版本发布。生产现有凭据、其他模板及其他绑定已核对保持原值。没有修改应用代码、重建镜像或重启服务；最终 `/health` 返回 `{"status":"ok"}`。

## Sub2API 格式转换与实际生成

七种有效生产预览均通过：单图裸 Base64、单图 Data URL、双图裸 Base64、双图 Data URL、混合数组、`b64_json` 对象、`url` 对象。相同图片的不同包装生成相同的上游请求哈希。另测 `data + mime_type` 对象，在统一接口归一化阶段返回 HTTP 400，未创建付费任务。

| 统一接口输入 | 模板转换结果 |
|---|---|
| `images: ["<裸 Base64>"]` | 补齐 MIME，发送 Data URL 字符串数组 |
| `images: ["data:image/png;base64,..."]` | 发送 Data URL 字符串数组 |
| 裸 Base64、Data URL 的多图或混合数组 | 分别转换，保留数组顺序 |
| `images: [{"b64_json":"...","mime_type":"image/png"}]` | 转换为 Data URL 字符串数组 |
| `images: [{"url":"data:image/png;base64,..."}]` | 转换为 Data URL 字符串数组 |
| `images: [{"data":"...","mime_type":"image/png"}]` | 不支持该统一输入包装，返回 `invalid_reference` |

真实生产生成时通过 `public_profile_id` 固定账号 #2150，核对了账号、实际发送请求哈希及计费结算状态：

| 输入 | 成功任务 | 最终验证 |
|---|---|---|
| 单图裸 Base64 数组 | `mt_283f6944-d9f5-46a7-bb4f-490fecc1419b` | completed、settled，完整解码通过 |
| 双图裸 Base64 数组 | `mt_27aa28dd-bae0-4990-81b7-e44676304ee6` | completed、settled，完整解码通过 |
| `b64_json + mime_type` 对象数组 | `mt_23772dbc-1854-45b3-bb18-3bfac427d564` | completed、settled，完整解码通过 |

三次均通过 Sub2API `/v1/videos/{id}/content` 下载真实 MP4，编码 H.264/AAC，1280 × 720，时长约 4.032 秒。本次生产生成无须补交重试。

统一接口示例：

```json
{
  "model": "gemini-omni-flash",
  "prompt": "Reference shapes move gently. Static camera.",
  "seconds": 4,
  "ratio": "16:9",
  "resolution": "720p",
  "images": [
    {"b64_json":"<第一张图片的裸 Base64>","mime_type":"image/png"},
    {"b64_json":"<第二张图片的裸 Base64>","mime_type":"image/png"}
  ]
}
```

单图也使用数组。统一接口采用 `images`，本次没有增加 `image_urls` 别名或标量图片输入。业务请求仍按其分组和能力配置调度；上述生产测试通过能力标识固定了目标账号。

## 证据与恢复依据

- 同目录 `foxrouter-base64-20261104-evidence.json` 保存 24 个提交回执与最终状态、修改前后模板和绑定、预览哈希、生产任务结果及视频解码记录；不包含 Key。
- 服务器证据及成品目录：`/root/sub2api-foxrouter-base64-tests-20261104/`，目录权限 0700；测试脚本不包含用户提供的 Key。
- 如需恢复配置，应依据备份中的原模板、账号模型引用及原分组绑定，通过管理 API 进行新的受控保存；不应回写整个旧账号对象。
