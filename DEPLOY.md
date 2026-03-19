# GopherAI V1 + RAG Deployment

## Stack

- MySQL
- Redis Stack (required for RediSearch / vector index)
- RabbitMQ
- Go backend
- Vue frontend

## Environment

1. Copy `.env.example` to `.env`.
2. Fill `ARK_API_KEY`.
3. Fill `SMTP_EMAIL` and `SMTP_AUTHCODE` if you want captcha and registration mail delivery.
4. Set `RAG_EMBEDDING_MODEL` to a valid Ark embedding model ID available in your account.
5. Set `RAG_DIMENSION` to the actual vector dimension returned by that embedding model.

The backend will use:

- `OPENAI_API_KEY` / `ARK_API_KEY` for model access
- `OPENAI_BASE_URL` for standard chat model calls
- `VISION_BASE_URL` / `VISION_MODEL_NAME` / `VISION_PROMPT` for optional image-understanding overrides; if left empty, the backend falls back to `OPENAI_BASE_URL` and `OPENAI_MODEL_NAME`
- `SMTP_EMAIL` / `SMTP_AUTHCODE` for registration and captcha mail delivery
- `RAG_*` variables for the RAG model and embedding calls

## Start

```bash
docker compose up -d --build
```

## Ports

- Frontend: `http://localhost:${FRONTEND_HOST_PORT}`
- Backend: `http://localhost:${BACKEND_HOST_PORT}`
- MySQL: `localhost:${MYSQL_HOST_PORT}`
- Redis Stack: `localhost:${REDIS_HOST_PORT}`
- RabbitMQ AMQP: `localhost:${RABBITMQ_AMQP_PORT}`
- RabbitMQ Management: `http://localhost:${RABBITMQ_MANAGEMENT_PORT}`

## Notes

- Image recognition now uses an OpenAI-compatible multimodal model instead of local ONNX inference.
- RAG requires Redis Stack. Plain Redis is not enough because the project uses `FT.CREATE` / vector search commands.
- `.env.example` is a template only. Do not commit your real `.env` or any live API keys.
