# 图片音频视频分组的音频生产验收

生产分组 #66 的公开音频目录提供以下两个音乐模型，均由账号 #2193 和 `music-chat-json` v1 处理。

| 公开模型 | 生产售价 | 验收记录 |
| --- | ---: | --- |
| `lyria-3-pro` | ¥0.60 / 次 | 本次生产实测完成并结算。成品下载 HTTP 200，`ffprobe` 确认为 147.672 秒、48 kHz、双声道 MP3。 |
| `lyria-3.5` | ¥1.20 / 次 | 生产已有完成、交付并结算的任务。 |

使用分组 #66 的 Sub2API 密钥向 `POST /v1/audio/generations` 提交以下 JSON。模板把 `prompt` 映射到上游 Chat 请求中的用户消息。

```json
{
  "model": "lyria-3-pro",
  "prompt": "创作一段轻柔的纯音乐，以钢琴和弦乐为主，无人声。"
}
```

保存响应中的任务 ID，用同一密钥查询 `GET /v1/tasks/{id}`，再从 `data[].content_url` 下载成品。本次验收任务为 `mt_a5d0e013-f870-45b0-901c-1c4c3cb38564`，实扣 ¥0.60。 [生产媒体目录](https://code.aicodeme.xyz/api/v1/public/media/catalog)

## 已停用的 BBlabu 路由

BBlabu 语音账号 #2356 和音乐音效账号 #2357 的生产基址为 `https://api.bblabu.chat`。以下模型从分组的公开目录下线，模板和临时价格记录保留在渠道 #6。

| 公开模型 | 模板配置 ID（均为 v1） | 临时售价 | 生产结果 |
| --- | --- | ---: | --- |
| `elevenlabs-v4-tts` | `speech-binary` | ¥4 / 千输入字符 | 上游 HTTP 502，无有效音频 |
| `gemini-tts` | `speech-binary` | ¥0.25 / 千输入字符 | 上游 HTTP 502，无有效音频 |
| `minimax-speech-2.8-turbo-tts` | `speech-binary` | ¥2 / 千输入字符 | 上游拒绝所提交的音色 |
| `minimax-speech-2.8-hd-tts` | `speech-binary` | ¥2 / 千输入字符 | 使用 MiniMax 普通话系统音色复测，上游 HTTP 502，无有效音频 |
| `mu1-muse-tts` | `speech-binary` | ¥250 / 千输入字符 | 上游 HTTP 502，无有效音频 |
| `elevenlabs-music` | `audio-bblabu-elevenlabs-music-async` | ¥15 / 次 | 上游报告完成，未取得可下载成品 |
| `elevenlabs-sound-effects-v2` | `audio-bblabu-elevenlabs-sfx-v2-async` | ¥2.75 / 次 | 上游报告完成，未取得可下载成品 |
| `elevenlabs-sound-effects-v3` | `audio-bblabu-elevenlabs-sfx-async` | ¥3.50 / 次 | 上游密钥白名单拒绝，测试预留已释放 |
| `su2-suno-v6`、`su2-suno-v6-mini` | `audio-bblabu-suno-async` | ¥1.25 / 次 | 上游报告完成，未取得可下载成品 |

异步模板通过 `POST /v1/music` 提交，使用 `GET /v1/music/{task_id}` 查询，并尝试从 `music_url` 数组读取成品。语音模板使用 `POST /v1/audio/speech` 并接收二进制音频。本目录的四个 BBlabu 模板 JSON 对应保留的生产配置。生产中三个模板的中文名称和说明已修复。

MiniMax HD 复测任务 `mt_8f9caba7-94c5-469e-ad6f-9142dd016671` 进入人工核对，实际扣费为零。相同请求未再次提交。 [MiniMax 系统音色](https://platform.minimax.cn/docs/faq/system-voice-id)

## 同组文字转语音补测

2026 年 12 月 9 日检查分组 #66 的九个活动账号。八个账号返回模型目录，Shouling 的目录请求返回 HTTP 403。可读取的目录中，其他两款文字转语音候选均来自 BBlabu 语音账号 #2356。

| 候选 | 实测结果 |
| --- | --- |
| `elevenlabs-dialogue` | 使用文档中的 Rachel 和 Adam 双人对白格式直连现有上游，返回 HTTP 502，错误码 `bad_response_body`。 |
| `voice-clone-tts` | 使用电脑合成的样本登记音色，返回 HTTP 201，随后查询列表确认已登记。Qwen3 和 Chatterbox 的短句请求均返回 HTTP 502，错误码 `bad_response_body`。 |

两个候选均未交付音频，未加入公开目录。测试上传的 R2 样本已删除，公开地址复查返回 HTTP 404。测试音色登记记录仍可在上游查到。生产分组的公开音频目录目前提供上表的两款音乐模型。 [BBlabu 音频文档](https://api.bblabu.ai/docs?category=audio) · [生产媒体目录](https://code.aicodeme.xyz/api/v1/public/media/catalog)
