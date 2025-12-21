# MyMessenger

Pet-проект мессенджера с аутентификацией на Go и PostgreSQL.

## Технологии

- **Backend**: Go (Gin framework)
- **Database**: PostgreSQL
- **Containerization**: Docker, Docker Compose
- **Authentication**: JWT

## Требования

- Docker
- Docker Compose

## Быстрый старт

1. Клонируйте репозиторий (если нужно)

2. Запустите приложение с помощью Docker Compose:

```bash
docker-compose up --build
```

3. Приложение будет доступно на `http://localhost:8080`

4. База данных PostgreSQL доступна на `localhost:5432`

## Функционал

### Аутентификация
- Регистрация новых пользователей
- Вход в систему с JWT токенами
- Защита API endpoints через JWT middleware

### Чаты
- Создание приватных чатов между двумя пользователями
- Создание групповых чатов с несколькими участниками
- Поиск пользователей для добавления в чаты
- Просмотр списка всех чатов пользователя
- Управление участниками групповых чатов

### Сообщения
- Отправка текстовых сообщений в чаты
- Просмотр истории сообщений с пагинацией
- Редактирование своих сообщений
- Удаление своих сообщений (soft delete)
- Отображение времени отправки и редактирования

### Frontend
- Современный и красивый UI с градиентами и анимациями
- Адаптивный дизайн для разных устройств
- Реальное время обновления данных
- Удобный поиск по чатам и пользователям

## API Endpoints

### Публичные endpoints

#### Регистрация
```bash
POST /api/register
Content-Type: application/json

{
  "username": "testuser",
  "password": "testpass"
}
```

#### Вход
```bash
POST /api/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "testpass"
}

Response:
{
  "token": "jwt-token-here"
}
```

#### Health Check
```bash
GET /api/health

Response:
{
  "status": "ok"
}
```

### Защищенные endpoints (требуют Bearer token в заголовке Authorization)

#### Чаты

**Создать приватный чат**
```bash
POST /api/chats/private
Authorization: Bearer <token>
Content-Type: application/json

{
  "user_id": 2
}
```

**Создать групповой чат**
```bash
POST /api/chats/group
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Моя группа",
  "member_ids": [2, 3, 4]
}
```

**Получить список чатов пользователя**
```bash
GET /api/chats
Authorization: Bearer <token>
```

**Получить информацию о чате**
```bash
GET /api/chats/:id
Authorization: Bearer <token>
```

**Добавить участника в чат**
```bash
POST /api/chats/:id/members
Authorization: Bearer <token>
Content-Type: application/json

{
  "user_id": 5
}
```

**Удалить участника из чата**
```bash
DELETE /api/chats/:id/members
Authorization: Bearer <token>
Content-Type: application/json

{
  "user_id": 5
}
```

**Поиск пользователей**
```bash
GET /api/users/search?q=username
Authorization: Bearer <token>
```

#### Сообщения

**Отправить сообщение**
```bash
POST /api/chats/:id/messages
Authorization: Bearer <token>
Content-Type: application/json

{
  "content": "Привет!"
}
```

**Получить сообщения чата**
```bash
GET /api/chats/:id/messages?limit=50&offset=0
Authorization: Bearer <token>
```

**Редактировать сообщение**
```bash
PUT /api/messages/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "content": "Исправленное сообщение"
}
```

**Удалить сообщение**
```bash
DELETE /api/messages/:id
Authorization: Bearer <token>
```

## Структура проекта

```
MyMessenger/
├── auth/                           # Backend сервис
│   ├── cmd/                        # Точка входа приложения
│   │   └── main.go                 # Главный файл с роутингом
│   ├── config/                     # Конфигурация
│   │   └── config.go               # Загрузка переменных окружения
│   ├── internal/                   # Внутренние пакеты
│   │   ├── database/               # Подключение к БД
│   │   │   └── postgres.go
│   │   ├── handlers/               # HTTP обработчики
│   │   │   ├── auth_handler.go     # Аутентификация
│   │   │   ├── chat_handler.go     # Управление чатами
│   │   │   └── message_handler.go  # Управление сообщениями
│   │   ├── middleware/             # Middleware
│   │   │   └── auth_middleware.go  # JWT аутентификация
│   │   ├── models/                 # Модели данных
│   │   │   ├── user.go
│   │   │   └── chat.go             # Chat, Message, ChatMember
│   │   ├── repository/             # Репозитории для работы с БД
│   │   │   ├── user.go
│   │   │   ├── chat.go
│   │   │   └── message.go
│   │   └── service/                # Бизнес-логика
│   │       ├── auth_service.go
│   │       ├── chat_service.go
│   │       └── message_service.go
│   └── pkg/                        # Публичные пакеты
│       ├── hash/                   # Хеширование паролей
│       │   └── bcrypt.go
│       └── jwt/                    # JWT токены
│           └── jwt.go
├── frontend/                       # Frontend
│   ├── index.html                  # Страница входа
│   ├── register.html               # Страница регистрации
│   ├── chat.html                   # Главная страница мессенджера
│   ├── style.css                   # Стили (600+ строк)
│   └── js/                         # JavaScript
│       ├── api.js                  # API клиент
│       ├── auth.js                 # Утилиты аутентификации
│       └── messenger.js            # Логика мессенджера (400+ строк)
├── Dockerfile                      # Docker образ для приложения
├── docker-compose.yml              # Docker Compose конфигурация
├── init.sql                        # SQL скрипт для инициализации БД
├── .dockerignore                   # Исключения для Docker
└── go.mod                          # Go модули
```

## Размер кодовой базы

- **Backend (Go)**: ~2000+ строк кода
  - Модели и репозитории: ~600 строк
  - Сервисы: ~300 строк
  - Хендлеры: ~400 строк
  - Middleware и утилиты: ~150 строк
  - Конфигурация и главный файл: ~100 строк

- **Frontend (HTML/CSS/JS)**: ~1500+ строк кода
  - HTML: ~300 строк
  - CSS: ~600 строк
  - JavaScript: ~600 строк

- **База данных**: ~50 строк SQL с индексами

**Общий объем: ~3500+ строк кода**

## Docker Compose сервисы

- **postgres**: PostgreSQL база данных
  - Порт: 5432
  - База данных: messenger_db
  - Пользователь: messenger_user
  - Пароль: messenger_pass

- **auth**: Go приложение (Auth сервис)
  - Порт: 8080
  - Зависит от postgres

## Переменные окружения

Переменные окружения задаются в `docker-compose.yml`:

- `DB_URL`: Строка подключения к PostgreSQL
- `JWT_KEY`: Секретный ключ для JWT токенов

**Важно**: В продакшене обязательно измените `JWT_KEY` на безопасный случайный ключ!

## Команды Docker Compose

Запуск в фоновом режиме:
```bash
docker-compose up -d
```

Остановка:
```bash
docker-compose down
```

Остановка с удалением volumes (данные БД будут удалены):
```bash
docker-compose down -v
```

Просмотр логов:
```bash
docker-compose logs -f
```

Пересборка образов:
```bash
docker-compose build --no-cache
```

## Разработка

Для локальной разработки без Docker:

1. Установите PostgreSQL
2. Создайте базу данных и пользователя
3. Создайте `.env` файл с переменными:
   ```
   DB_URL=postgres://user:password@localhost:5432/dbname?sslmode=disable
   JWT_KEY=your-secret-key
   ```
4. Выполните `init.sql` для создания таблиц
5. Запустите приложение:
   ```bash
   cd auth/cmd
   go run main.go
   ```

## Лицензия

Pet-проект для обучения.

