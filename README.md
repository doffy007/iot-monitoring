# IoT Monitoring System

Backend untuk monitoring device IoT dengan automatic data delivery ke client via webhook.

## Tech Stack

- Go 1.24 + Gin
- PostgreSQL (database)
- Redis (queue)
- Sonyflake (ID generator)

## Quick Start

### Option 1: Docker (Recommended)

```bash
# Build dan jalankan semua services
docker-compose up --build -d

# Atau kalau sudah pernah build
docker-compose up -d
```

Services yang akan jalan:
- API Server: `http://localhost:8080`
- Worker: Background process
- PostgreSQL: Port 5432
- Redis: Port 6379

### Option 2: Manual Setup

#### 1. Setup Database

```bash
createdb iot_monitoring
psql -d iot_monitoring -f migrations/*.sql
```

#### 2. Configuration

Copy `.env.example` ke `.env` dan sesuaikan:

```env
DATABASE_URL=localhost
DATABASE_PORT=5432
DATABASE_NAME=iot_monitoring
DATABASE_USERNAME=postgres
DATABASE_PASSWORD=postgres

REDIS_HOST=localhost
REDIS_PORT=6379
```

#### 3. Install & Run

```bash
go mod download

# Terminal 1: API Server
go run cmd/api/main.go

# Terminal 2: Worker
go run cmd/worker/main.go
```

API: `http://localhost:8080`

## API Documentation

Import file `IoT_Monitoring_API.postman_collection.json` yang ada di root folder ke Postman untuk dokumentasi lengkap semua endpoints.

**Main Endpoints:**
- `/api/v1/devices` - Device management
- `/api/v1/sensors` - Sensor management
- `/api/v1/sensor-data` - Sensor data & webhook delivery
- `/api/v1/job-logs` - Job monitoring

## How It Works

### Data Delivery Flow

```
Client POST sensor data
    ↓
Save to DB (status: pending)
    ↓
Push to Redis Queue (status: queued)
    ↓
Worker picks job
    ↓
Send to webhook → Success (status: sent)
                → Failed (retry up to 3x)
```

### Retry Mechanism

- Max retries: 3 kali
- Job otomatis di-requeue kalau gagal
- Semua dicatat di job_logs untuk audit

### Job Status

- `processing` - sedang dikirim
- `completed` - berhasil dikirim
- `failed` - gagal setelah 3x retry
- `retrying` - akan dicoba lagi

## Example Usage

### 1. Create Device & Sensor

Lihat contoh di Postman collection.

### 2. Send Sensor Data with Webhook

```bash
POST /api/v1/sensor-data
{
  "sensor_id": "123456",
  "value": 25.5,
  "timestamp": "2025-12-18T10:00:00Z",
  "client_url": "https://webhook.site/your-id"
}
```

Data otomatis dikirim ke webhook yang ditentukan.

### 3. Monitor Jobs

```bash
GET /api/v1/job-logs?status=failed
```

Lihat jobs yang gagal untuk debugging.

## Architecture

```
┌─────────┐      ┌─────────┐      ┌───────┐
│  Client │ ───> │   API   │ ───> │ Redis │
└─────────┘      └─────────┘      └───────┘
                      │                │
                      v                v
                 ┌──────────┐    ┌────────┐
                 │PostgreSQL│    │ Worker │
                 └──────────┘    └────────┘
                                      │
                                      v
                                ┌──────────┐
                                │ Webhook  │
                                │  Client  │
                                └──────────┘
```

## Project Structure

```
iot-monitoring/
├── cmd/
│   ├── api/          # API server
│   └── worker/       # Background worker
├── internal/
│   ├── config/       # Configuration
│   ├── database/     # Database connection
│   ├── handler/      # HTTP handlers
│   ├── models/       # Data models
│   ├── queue/        # Redis queue
│   ├── repository/   # Database operations
│   ├── service/      # Business logic
│   └── worker/       # Job processing
├── migrations/       # SQL migrations
└── .env             # Configuration file
```

## Notes

- Device & Sensor IDs menggunakan Sonyflake (64-bit distributed ID)
- Soft delete untuk Device & Sensor
- Job logs immutable (tidak bisa diedit/dihapus)
- Worker otomatis retry failed jobs

## License

MIT