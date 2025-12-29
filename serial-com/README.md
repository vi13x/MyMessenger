# Serial COM Port Service

Микросервис для работы с COM портами (serial communication) в Windows/Linux/Mac.

## Возможности

- Чтение данных из COM порта
- Запись данных в COM порт
- Список доступных COM портов
- HTTP API для управления
- Health check endpoint

## Зависимости

- Go 1.24+
- Библиотека `go.bug.st/serial` для работы с serial портами
- Gin framework для HTTP API

## Установка зависимостей

```bash
cd serial-com
go mod download
go mod tidy
```

**Примечание**: При первом запуске выполните `go mod tidy` для скачивания всех зависимостей, включая `go.bug.st/serial`.

## Использование

### Локальный запуск

```bash
go run main.go -port COM1 -baud 9600 -http :8081
```

### С переменными окружения

```bash
export SERIAL_PORT=COM1
export BAUD_RATE=9600
export READ_TIMEOUT=1000
go run main.go
```

### Docker

```bash
docker-compose -f docker/serial-com/docker-compose.yml up
```

### Kubernetes

```bash
kubectl apply -f k8s/serial-com-deployment.yaml
kubectl apply -f k8s/serial-com-service.yaml
```

## API Endpoints

### Health Check

```bash
GET /health
```

Ответ:
```json
{
  "status": "ok",
  "serial_port": "COM1"
}
```

### Получить конфигурацию

```bash
GET /api/config
```

Ответ:
```json
{
  "port": "COM1",
  "baud_rate": 9600,
  "read_timeout_ms": 1000
}
```

### Читать данные

```bash
GET /api/read
```

Ответ:
```json
{
  "data": "Hello from COM port!",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

### Записать данные

```bash
POST /api/write
Content-Type: application/json

{
  "data": "Hello COM port!"
}
```

Ответ:
```json
{
  "message": "Data written successfully",
  "data": "Hello COM port!"
}
```

### Список доступных портов

```bash
GET /api/ports
```

Ответ:
```json
{
  "ports": ["COM1", "COM2", "COM3"]
}
```

## Параметры командной строки

- `-port`: Имя COM порта (по умолчанию: COM1 или из переменной SERIAL_PORT)
- `-baud`: Скорость передачи (по умолчанию: 9600 или из переменной BAUD_RATE)
- `-timeout`: Таймаут чтения в миллисекундах (по умолчанию: 1000 или из переменной READ_TIMEOUT)
- `-http`: HTTP порт (по умолчанию: :8081)

## Переменные окружения

- `SERIAL_PORT`: Имя COM порта
- `BAUD_RATE`: Скорость передачи (baud rate)
- `READ_TIMEOUT`: Таймаут чтения в миллисекундах

## Примечания для Windows

В Windows COM порты имеют имена COM1, COM2, COM3 и т.д.

Для работы с COM портами в Docker на Windows может потребоваться:
1. Использовать named pipe
2. Настроить volume mount для устройства
3. Использовать privileged mode

## Примечания для Linux/Mac

В Linux/Mac COM порты обычно находятся в `/dev/ttyUSB0`, `/dev/ttyS0`, `/dev/ttyACM0` и т.д.

Пример:
```bash
go run main.go -port /dev/ttyUSB0 -baud 9600
```

## Безопасность

⚠️ **Важно**: Этот сервис не имеет аутентификации по умолчанию. Для production добавьте:
- JWT аутентификацию
- HTTPS
- Rate limiting
- IP whitelist

## Разработка

### Сборка

```bash
go build -o serial-com-service .
```

### Запуск тестов

```bash
go test ./...
```

### Форматирование кода

```bash
go fmt ./...
```

