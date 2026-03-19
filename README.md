# GopherAI RAG

一个基于 `Go + Gin + Vue 3` 构建的 AI 应用平台，支持：

- 用户注册、登录、JWT 鉴权
- 多轮会话与历史消息管理
- 基于 Redis Vector Search 的 RAG 知识库问答
- 基于 OpenAI 兼容接口的多模态图片理解
- MySQL / Redis / RabbitMQ / 前后端一体化 Docker 部署


## 功能概览

### 1. AI 对话
- 普通对话模式
- 流式返回
- 会话历史拉取
- 会话标题按首问自动生成
- 会话删除

### 2. RAG 知识库问答
- 上传 `.txt` / `.md` 文档
- 文档切块（`chunk + overlap`）
- 向量化后写入 Redis Stack
- 用户级知识库隔离
- 知识库文件列表查看与删除
- 相似度过滤、引用式回答、无命中回退

### 3. 图片理解
- 上传图片到 `/api/v1/image/recognize`
- 后端调用 OpenAI 兼容多模态模型
- 返回对图片内容的文本描述

## 技术栈

### 后端
- Go 1.24
- Gin
- GORM
- MySQL
- Redis Stack
- RabbitMQ
- CloudWeGo Eino

### 前端
- Vue 3
- Vue Router
- Element Plus

### AI 能力
- OpenAI 兼容聊天模型
- OpenAI 兼容多模态模型
- Redis Vector Search / RediSearch

## 项目结构

```text
.
├─ common/             # AI、RAG、Redis、RabbitMQ、图片理解等基础能力
├─ config/             # TOML 配置与环境变量覆盖
├─ controller/         # HTTP 控制器
├─ dao/                # 数据访问层
├─ model/              # 数据模型
├─ router/             # 路由注册
├─ service/            # 业务逻辑
├─ utils/              # 工具函数
├─ vue-frontend/       # 前端项目
├─ docker-compose.yml  # 一键部署
└─ DEPLOY.md           # 部署说明
```

## 快速开始

### 1. 准备环境变量

复制模板：

```bash
cp .env.example .env
```

至少需要填写：

- `ARK_API_KEY`
- `RAG_EMBEDDING_MODEL`
- `RAG_DIMENSION`

如果你希望注册验证码邮件可用，还需要填写：

- `SMTP_EMAIL`
- `SMTP_AUTHCODE`

### 2. 启动服务

```bash
docker compose up -d --build
```

### 3. 访问地址

- 前端：`http://localhost:8080`
- 后端：`http://localhost:9090`
- RabbitMQ 管理台：`http://localhost:15673`
- MySQL：`localhost:3307`
- Redis Stack：`localhost:6380`

说明：
- 后端根路径 `/` 返回 `404` 是正常现象，接口都挂在 `/api/v1/...` 下。

## 关键环境变量

| 变量 | 说明 |
|---|---|
| `ARK_API_KEY` | 豆包 / Ark API Key |
| `OPENAI_BASE_URL` | OpenAI 兼容接口地址 |
| `OPENAI_MODEL_NAME` | 普通聊天模型 |
| `VISION_BASE_URL` | 图片理解模型接口地址，可留空 |
| `VISION_MODEL_NAME` | 图片理解模型名称，可留空 |
| `VISION_PROMPT` | 图片理解默认提示词，可留空 |
| `RAG_BASE_URL` | RAG 聊天模型接口地址 |
| `RAG_CHAT_MODEL` | RAG 问答使用的聊天模型 |
| `RAG_EMBEDDING_MODEL` | 向量模型 |
| `RAG_DIMENSION` | 向量维度，必须与 embedding 模型一致 |
| `SMTP_EMAIL` | 发信邮箱 |
| `SMTP_AUTHCODE` | SMTP 授权码 |

如果 `VISION_BASE_URL` / `VISION_MODEL_NAME` 留空，后端会回退到：

- `OPENAI_BASE_URL`
- `OPENAI_MODEL_NAME`

## 使用流程

### 普通对话
1. 注册 / 登录
2. 进入 `AI Chat`
3. 选择 `Doubao Chat`
4. 直接发送消息

### RAG 问答
1. 登录后进入 `AI Chat`
2. 选择 `RAG KB QA`
3. 上传 `.txt` 或 `.md`
4. 发送问题
5. 查看知识库回答与引用内容

### 图片理解
1. 进入 `Image Recognition`
2. 上传图片
3. 等待模型返回图片内容描述

## Docker 部署说明

当前 `docker-compose.yml` 已包含：

- MySQL
- Redis Stack
- RabbitMQ
- Go 后端
- Vue 前端

只需要：

1. 正确配置 `.env`
2. 执行 `docker compose up -d --build`


## 注意事项

### 1. RAG 向量维度必须匹配
`RAG_DIMENSION` 必须与 `RAG_EMBEDDING_MODEL` 实际输出维度一致，否则 Redis 向量索引会失败。

### 2. RAG 依赖 Redis Stack
普通 Redis 不够，必须使用支持 `FT.CREATE` 和向量搜索的 Redis Stack / RediSearch。






