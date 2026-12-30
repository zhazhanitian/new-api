# MAPI 更新日志

本日志只记录正式版本中调用方和后台能够感知的变化，不记录日常代码提交和内部技术调整。各版本的任务明细见同目录下的 `v1.1.x.md`。

## v1.1.3 (2026-12-30)

- 新增 15 个 3D 生成模型：`hy-3d-3.6`、`hy-3d-3.6-flash`、`hy-3d-express`、`hy-3d-polygen-image`、`hy-3d-polygen-image-3.0`、`hy-3d-polygen-flash-image-3.0`、`miora-3d-t1`、`miora-3d-1.2`、`tripo-3d-3.5`、`tripo-3d-3.1`、`tripo-3d-p1`、`tripo-3d-p2`、`hi3d-3.0`、`hi3d-2.1`、`rodin-gen-3d-2.5`。创建仍走 `POST /v1/3d/generations`，查询仍走 `GET /v1/3d/generations/{task_id}`。
- 混元和 Miora 按 `0.12 元/积分` 计费，Tripo 按 `0.07 元/积分`，Hi3D 按 `0.1526 元/积分`。`rodin-gen-3d-2.5` 按档位计费：默认 Medium `2.72 元/次`，High / Extreme-High `5.44 元/次`，12K 贴图分别为 `13.60 元/次` 和 `16.32 元/次`。模型广场详情会列出 Rodin 这四档价格。
- 公开接口文档里的 3D 创建页按豆包、影眸、数美、混元、Tripo、Hi3D、Rodin 拆成系列菜单。腾讯旧版任务接口模型放到「已下架」页，页面顶部直接列出已下架模型 ID。各系列创建页的 `model` 字段会列出本页可用模型 ID。
- 生产更新后需要对 PostgreSQL 执行一次 `bin/migration_v1.1.3_tokenhub_3d.sql`。脚本会补齐这 15 个模型、价格和 TokenHub 渠道；如果库里还没有 TokenHub 渠道，会先写入占位密钥，部署后需要改成真实 API Key。

## v1.1.2 (2026-12-24)

- `doubao-seed-tts-3.0` 改为按官方计费字符扣费。汉字（包括日文汉字）每个计 2 个字符，其余字符每个计 1 个。其他语音模型仍按原来的字符个数计费。
- 模型广场为豆包语音补上合成、音色列表和音色复刻端点，不再落到对话接口。
- `doubao-seed-tts-3.0` 在模型广场按万字符展示售价，当前为 `1.47 元/万字符`，不再显示 `/ 1M Tokens` 和补全价格。

## v1.1.1 (2026-12-23)

- 新增豆包语音合成 3.0，调用方模型名 `doubao-seed-tts-3.0`。语音合成走 `POST /v1/audio/speech`，`voice` 填系统音色或已激活的复刻音色，正文用 `text` 或 `ssml`，最长 10000 字。默认返回音频流；`enable_subtitle` 为 true 时返回带字幕时间戳的 JSONL。
- 新增音色列表 `GET /v1/audio/voices`、复刻音色查询 `GET /v1/audio/voices/:id`，以及音色注册 `POST /v1/audio/voices/clone`。
- 合成接口只使用官方字段。格式走 `output_format`，语速和指令走 `voice_settings`。售价按 `1.47 元/万字符`。
- 公开接口文档补齐豆包语音的官方参数、系统音色、语种、表达指令和音频情感标签。
