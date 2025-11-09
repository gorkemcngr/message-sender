# Message Sender API

Automatic message sending system. Retrieves 2 unsent messages from the database every 2 minutes and sends them to a webhook.

## Features

- ✅ Automatically sends 2 messages every 2 minutes
- ✅ Idempotency control (Redis)
- ✅ Auto-start on deployment
- ✅ Start/Stop API endpoints
- ✅ Get sent messages list API endpoint
- ✅ Swagger documentation

## Technologies

- Go 1.23+, PostgreSQL, Redis (optional), Echo, sqlx, Swagger

## Installation

### 1. Clone and start services

```bash
git clone <repository-url>
cd message-sender
docker-compose up -d
```

### 2. Create database schema

```bash
docker exec -it msg-sender-postgres psql -U postgres -d message_sender
```

```sql
CREATE TABLE IF NOT EXISTS messages (
  id BIGSERIAL PRIMARY KEY,
  "to" TEXT NOT NULL,
  content TEXT NOT NULL CHECK (char_length(content) <= 1000),
  status TEXT NOT NULL DEFAULT 'pending',
  picked_at TIMESTAMPTZ,
  picked_by TEXT,
  sent_at TIMESTAMPTZ,
  attempts INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_messages_status_id ON messages (status, id);
```

### 3. Configure

Copy example files and update with your values:

```bash
cp configs/config.yaml.example configs/config.yaml
cp configs/secrets.yaml.example configs/secrets.yaml
```

Edit `configs/secrets.yaml`:
```yaml
db:
  name: message_sender
  password: your_password
```

Edit `configs/config.yaml` with your webhook URL and auth key.

### 4. Run

```bash
go mod download
go run cmd/api/main.go
```

## API Endpoints

- `POST /start` - Start scheduler
- `POST /stop` - Stop scheduler
- `GET /status` - Check scheduler status
- `GET /messages` - Get sent messages list (ordered by sent_at DESC)
- `GET /swagger/index.html` - Swagger documentation

## Docker Commands

```bash
# Start services
docker-compose up -d

# Stop services
docker-compose down

# View logs
docker-compose logs -f

# Redis CLI
docker exec -it msg-sender-redis redis-cli
```

## Configuration

Environment variables:
- `CONFIG_PATH` (default: `configs/config.yaml`)
- `SECRET_PATH` (default: `configs/secrets.yaml`)

## Architecture

Domain-Driven Design (DDD) structure:
- **Domain Layer**: Business logic and models
- **Application Layer**: Use cases
- **Infrastructure Layer**: Database, Redis, HTTP clients
- **Interface Layer**: HTTP handlers
