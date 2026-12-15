# Безопасный сервис аутентификации

REST API сервис на Go с регистрацией, входом по JWT и защищённым эндпоинтом.
Хранение данных — PostgreSQL (поднимается через Docker).

## Возможности

- **Регистрация пользователя** — пароль хешируется bcrypt, валидация email и username
- **Вход в систему** — проверка пароля, выдача JWT-токена
- **Защищённый эндпоинт** — `/profile` доступен только с валидным Bearer-токеном
- **Защита от SQL-инъекций** — все запросы параметризованы (`$1, $2, ...`)

## API эндпоинты

| Метод | Путь       | Описание                  | Требует токен |
|-------|------------|---------------------------|---------------|
| POST  | `/register`| Регистрация пользователя  | Нет           |
| POST  | `/login`   | Вход в систему            | Нет           |
| GET   | `/profile` | Получить профиль          | **Да**        |
| GET   | `/health`  | Проверка состояния        | Нет           |

### Примеры запросов

Регистрация:

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","username":"testuser","password":"SecurePass123"}'
```

Вход (в ответе поле `token`):

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"SecurePass123"}'
```

Профиль с токеном:

```bash
curl http://localhost:8080/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Коды ответов

| Ситуация                                           | Код |
|----------------------------------------------------|-----|
| Успешная регистрация / вход                        | 200 |
| Некорректный JSON или данные                       | 400 |
| Неверный email или пароль, нет/невалидный токен    | 401 |
| Повторный username или email                       | 409 |
| Внутренняя ошибка сервера                          | 500 |

## Структура проекта

```
goprod/
├── main.go                  
├── internal/
│   ├── auth/
│   │   └── auth.go         
│   ├── data/
│   │   ├── json.go          
│   │   └── valid.go        
│   ├── dbase/
│   │   └── database.go      
│   ├── handlers/
│   │   ├── handlers.go      
│   │   └── responser/
│   │       └── response.go  
│   ├── models/
│   │   ├── models.go        
│   │   └── methods.go       
│   └── middleware/
│       └── middleware.go    
├── docker-compose.yml       
├── init.sql                 
├── .env.example             
├── go.mod / go.sum        
└── README.md                
```

## Быстрый старт

### 1. Настройка окружения

```bash
cp .env.example .env
```

Значения в `.env`:

- `JWT_SECRET` — секрет для подписи токенов, **не короче 32 символов**
- `SERVER_PORT` — порт сервера (по умолчанию `8080`)

### 2. Запуск базы данных

```bash
docker-compose up -d
docker-compose ps  
```

Схема применяется автоматически из `init.sql`.

### 3. Запуск сервера

```bash
go mod download
go run main.go
```

## Требования безопасности

- **Пароли** хранятся только в виде bcrypt-хеша (`$2a$...`), в открытом виде не логируются и не возвращаются.
- **SQL-запросы** параметризованы — конкатенация строк и `fmt.Sprintf` для построения запросов не используются.
- **JWT** проверяется в middleware: подпись, срок действия, формат заголовка `Authorization: Bearer <token>`.
- **Username** — белый список символов (латиница, цифры, `_`, `-`), длина от 3 до 30 символов.

## Проверка безопасности

```bash
# Хеши паролей в БД должны начинаться с $2a$ или $2b$
docker exec -it secure_service_db psql -U postgres -d secure_service \
  -c "SELECT email, password_hash FROM users;"
```

Токен из ответа `/login` можно расшифровать на специвлизированных сайтах по расшифровке jwt — в payload должны быть `user_id`, `email`, `username`.

## Устранение неполадок

- **БД не запускается** — `docker-compose logs postgres`, перезапуск через `docker-compose down && docker-compose up -d`
- **Ошибки компиляции** — `go mod tidy && go mod download`
- **Паника при старте** — проверьте, что `JWT_SECRET` в `.env` не короче 32 символов
