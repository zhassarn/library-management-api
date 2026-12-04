# Library Management API v2 (PostgreSQL + JWT)

Library Management API-дің екінші бөлімі. Бірінші бөлімдегі барлық функционал мен бизнес-ережелер сақталды, енді:

- деректер **PostgreSQL**-де сақталады (`database/sql` + `pgx` stdlib драйвері, ORM жоқ, тек параметрленген SQL);
- кітап беру және қайтару **транзакцияда** орындалады (`SELECT ... FOR UPDATE`, қатеде `ROLLBACK`);
- **JWT** аутентификациясы (bcrypt хештері) және **ADMIN / USER** рөлдері бойынша авторизация;
- маршруттар **публичный** және **қорғалған** болып бөлінген, middleware: логтау, JWT тексеру, рөл тексеру;
- **Swagger UI**: http://localhost:8080/swagger/

## 1. Талаптар

- Go 1.24+
- PostgreSQL 14+ (16 нұсқасында тексерілді)

## 2. PostgreSQL баптау

Дерекқор құру:

```bash
psql -U postgres -c "CREATE DATABASE library_db;"
```

SQL-скрипттер `migrations/` бумасында:

| Файл | Мазмұны |
|---|---|
| `001_init.sql` | `books`, `readers`, `loans`, `users` кестелері: PRIMARY KEY, FOREIGN KEY, NOT NULL, UNIQUE, CHECK, индекстер |
| `002_seed_data.sql` | бастапқы деректер: 5 кітап, 3 оқырман, 4 берілім (біреуі мерзімі өткен) |
| `003_create_admin.sql` | әкімші: `admin@library.kz` / `Admin123!` (құпиясөз bcrypt хеші түрінде) |

Екі тәсілдің бірін таңдаңыз:

**а) Автоматты (әдепкі).** `DB_AUTO_MIGRATE=true` болса, сервер іске қосылғанда скрипттерді ретімен орындайды. Орындалғандары `schema_migrations` кестесінде сақталады, сондықтан қайта орындалмайды.

**б) Қолмен:**

```bash
psql -U postgres -d library_db -f migrations/001_init.sql
psql -U postgres -d library_db -f migrations/002_seed_data.sql
psql -U postgres -d library_db -f migrations/003_create_admin.sql
```

## 3. Орта айнымалылары

`.env.example` файлын `.env` деп көшіріп, мәндерін толтырыңыз (сервер `.env` файлын өзі оқиды, жүйелік айнымалылардың басымдығы жоғары):

```bash
cp .env.example .env
```

| Айнымалы | Сипаттама | Әдепкі |
|---|---|---|
| `SERVER_PORT` | HTTP порты | `8080` |
| `DB_HOST`, `DB_PORT` | PostgreSQL адресі | `localhost`, `5432` |
| `DB_USER`, `DB_PASSWORD` | PostgreSQL пайдаланушысы | `postgres`, — |
| `DB_NAME` | Дерекқор аты | `library_db` |
| `DB_SSLMODE` | SSL режимі | `disable` |
| `DB_AUTO_MIGRATE` | Миграцияларды автоматты орындау | `true` |
| `JWT_SECRET` | JWT құпия кілті (кемінде 32 таңба, **міндетті**) | — |
| `JWT_TTL` | Токеннің жарамдылық мерзімі | `1h` |

## 4. Іске қосу

```bash
go mod tidy
go run ./cmd/server
```

`go mod tidy` тек бірінші рет керек: ол тәуелділіктерді (`pgx`, `golang-jwt`, `x/crypto`) жүктеп, `go.sum` файлын жасайды.

Тексеру:

```bash
go build ./...
go vet ./...
go test ./...
```

## 5. Әкімші құру

Публичный тіркелу (`POST /api/auth/register`) әрқашан **USER** рөлін береді. ADMIN рөлі тек SQL-скрипт арқылы беріледі:

- `migrations/003_create_admin.sql` дайын әкімшіні жасайды: `admin@library.kz` / `Admin123!`;
- бар пайдаланушыны әкімші ету:

```bash
psql -U postgres -d library_db -v email=aruzhan@mail.kz -f scripts/promote_admin.sql
```

Рөл өзгергеннен кейін жаңа токен алу керек (рөл токен ішінде сақталады).

## 6. JWT алу және қорғалған API-ге сұраныс

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@library.kz","password":"Admin123!"}'
```

Жауап:

```json
{
  "statusCode": 200,
  "isSuccess": true,
  "result": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "tokenType": "Bearer",
    "expiresAt": "2026-12-03T06:00:00+05:00",
    "user": { "id": 1, "username": "admin", "email": "admin@library.kz", "role": "ADMIN", "createdAt": "..." }
  },
  "errorCode": null,
  "errorMessage": null
}
```

Токенді `Authorization` тақырыбында жіберу:

```bash
curl http://localhost:8080/api/statistics -H "Authorization: Bearer <TOKEN>"
```

JWT ішінде: `userId`, `role`, `sub`, `iss`, `iat`, `exp`. Алгоритм — HS256, кілт `JWT_SECRET` айнымалысынан алынады.

Swagger-де: `POST /api/auth/login` → токенді көшіру → жоғарыдағы **Authorize** → токенді енгізу.

## 7. Архитектура

```
library-management-api/
├── cmd/
│   ├── server/main.go              серверді іске қосу, конфигурация, миграция, graceful shutdown
│   └── demo/main.go                демо-құралдар: мерзімі өткен токен, бір мезгілдегі берілімдер
├── internal/
│   ├── config/config.go            орта айнымалылары және .env
│   ├── database/postgres.go        қосылу (pgx), пул, Ping, WithTx (COMMIT/ROLLBACK), миграциялар
│   ├── repository/                 SQL-сұраныстар (book, reader, loan, user) — тек осы қабатта
│   ├── services/                   бизнес-ережелер, валидация, транзакциялар, JWT, bcrypt
│   ├── handlers/                   HTTP-өңдегіштер (SQL жоқ)
│   ├── middleware/                 logging.go, authentication.go (JWT), authorization.go (рөлдер)
│   ├── router/router.go            публичный / қорғалған маршруттар, 404 / 405
│   ├── response/response.go        бірыңғай жауап форматы
│   ├── docs/                       OpenAPI 3.0 + Swagger UI
│   ├── models/                     Book, Reader, Loan, User, Statistics
│   └── integration/                PostgreSQL интеграциялық тесттері
├── migrations/                     001_init.sql, 002_seed_data.sql, 003_create_admin.sql
├── scripts/promote_admin.sql       пайдаланушыға ADMIN рөлін беру
├── postman_collection.json         20 сценарий
├── .env.example
└── go.mod
```

Сұраныс жолы:

```
Logging → Recovery → Router → Authenticate (JWT) → RequireRoles → Handler → Service → Repository → PostgreSQL
```

- **handlers** SQL орындамайды — тек JSON, path/query параметрлер және жауап;
- **services** бизнес-ережелерді тексереді және транзакцияларды басқарады;
- **repository** барлық SQL-сұраныстарды `$1, $2 ...` параметрлерімен орындайды; әр сұраныс `context.WithTimeout` (5 с) арқылы шектелген.

## 8. Endpoints (23)

| Әдіс | Endpoint | Рұқсат |
|---|---|---|
| GET | /api/health | публичный |
| GET | /api/health/db | публичный |
| POST | /api/auth/register | публичный |
| POST | /api/auth/login | публичный |
| GET | /api/auth/me | USER, ADMIN |
| GET | /api/books | USER, ADMIN |
| GET | /api/books/{id} | USER, ADMIN |
| GET | /api/books/search | USER, ADMIN |
| POST | /api/books | ADMIN |
| PUT | /api/books/{id} | ADMIN |
| DELETE | /api/books/{id} | ADMIN |
| GET | /api/readers | ADMIN |
| GET | /api/readers/{id} | ADMIN |
| POST | /api/readers | ADMIN |
| PUT | /api/readers/{id} | ADMIN |
| DELETE | /api/readers/{id} | ADMIN |
| GET | /api/readers/{id}/loans | ADMIN |
| GET | /api/loans | ADMIN |
| GET | /api/loans/{id} | ADMIN |
| GET | /api/loans/active | ADMIN |
| POST | /api/loans | ADMIN |
| PUT | /api/loans/{id}/return | ADMIN |
| GET | /api/statistics | ADMIN |

Тапсырма мәтінінде 19 + 5 = 24 деп көрсетілген, бірақ бірінші бөлімнің кестелерінде 18 endpoint бар; олардың барлығы сақталып, 5 жаңасы қосылды.

## 9. HTTP-кодтар

| Код | Жағдай | errorCode мысалдары |
|---|---|---|
| 200 / 201 | Сәтті | — |
| 400 | Қате деректер | INVALID_JSON, VALIDATION_ERROR, INVALID_ID |
| 401 | Токен жоқ / жарамсыз / мерзімі өткен, қате құпиясөз | TOKEN_MISSING, TOKEN_INVALID, TOKEN_EXPIRED, INVALID_CREDENTIALS |
| 403 | Рөл жеткіліксіз | FORBIDDEN |
| 404 | Ресурс / маршрут жоқ | BOOK_NOT_FOUND, READER_NOT_FOUND, ROUTE_NOT_FOUND |
| 405 | Әдіс қолдау көрсетілмейді | METHOD_NOT_ALLOWED |
| 409 | Бизнес-ереже бұзылды | BOOK_NOT_AVAILABLE, EMAIL_ALREADY_EXISTS, LOAN_LIMIT_EXCEEDED, LOAN_ALREADY_RETURNED, READER_NOT_ACTIVE, BOOK_HAS_ACTIVE_LOANS |
| 500 | Күтпеген қате | INTERNAL_ERROR, DB_QUERY_ERROR |
| 503 | PostgreSQL қолжетімсіз | DB_UNAVAILABLE |

`/api/health/db` тек `{"database":"UP"}` немесе 503 қайтарады — хост, порт, пайдаланушы аты жауапта көрсетілмейді.

## 10. Транзакциялар

**Кітап беру** (`POST /api/loans`) бір транзакцияда:

1. `SELECT ... FROM books WHERE id = $1 FOR UPDATE` — кітап жолын құлыптау (жоқ болса 404);
2. `UPDATE books SET available_copies = available_copies - 1 WHERE id = $1 AND available_copies > 0` — дана болмаса 409 BOOK_NOT_AVAILABLE;
3. `SELECT ... FROM readers WHERE id = $1 FOR UPDATE` — оқырман бар және белсенді ме;
4. белсенді берілімдер саны < 5;
5. `INSERT INTO loans ...`;
6. `COMMIT`. Кез келген қатеде — `ROLLBACK` (лог: `TRANSACTION ROLLBACK: ...`).

Дана саны 2-қадамда азайтылады, сондықтан 3–5-қадамдардағы қате кезінде ROLLBACK шынымен өзгерісті қайтарады. `FOR UPDATE` құлпы бір мезгілдегі сұраныстарды кезекке қояды, ал `CHECK (available_copies >= 0)` шектеуі қосымша қорғаныс болып табылады.

**Кітапты қайтару** (`PUT /api/loans/{id}/return`): берілімді `FOR UPDATE` құлыптау → қайтарылған ба тексеру → `returned_at`, `is_returned` жаңарту → `available_copies + 1` → `COMMIT`.

Кітапты/оқырманды жаңарту және жою да транзакцияда (белсенді берілімдерді тексерумен) орындалады.

## 11. Демо-құралдар

Мерзімі өткен JWT (9-сценарий үшін, `.env` ішіндегі `JWT_SECRET` қолданылады):

```bash
go run ./cmd/demo expired-token
```

Соңғы данаға бір мезгілде 10 сұраныс (18-сценарий):

```bash
go run ./cmd/demo concurrent-loans -token <ADMIN_TOKEN> -book 5 -n 10
```

## 12. Тесттер

`go test ./...` — 23 тест:

| Файл | Тесттер |
|---|---|
| `internal/services/validation_test.go` | кітап, оқырман/email, тіркелу, берілім валидациясы, статистика функциялары |
| `internal/services/auth_test.go` | JWT жасау/тексеру, мерзімі өткен токен, жарамсыз/бөтен/өзгертілген токен, bcrypt |
| `internal/router/router_test.go` (httptest) | /api/health, /api/health/db → 503, 401 (жоқ/жарамсыз/мерзімі өткен), USER → 403, 400, 404/405 |
| `internal/integration/integration_test.go` (PostgreSQL) | CRUD және сақталу, UNIQUE шектеулер, транзакция COMMIT/ROLLBACK, соңғы данаға 10 бір мезгілдегі сұраныс, 5 берілім шегі және жою ережелері, SQL-инъекция, статистика, толық HTTP auth ағыны |

Интеграциялық тесттер `TEST_DATABASE_URL` орнатылғанда ғана орындалады (бос болса — skip). **Назар аударыңыз:** тест дерекқорының `public` схемасы тазаланады, сондықтан бөлек дерекқор қолданыңыз:

```bash
psql -U postgres -c "CREATE DATABASE library_test;"
```

Linux/macOS:

```bash
TEST_DATABASE_URL="postgres://postgres:ПАРОЛЬ@localhost:5432/library_test?sslmode=disable" go test -v ./...
```

Windows PowerShell:

```powershell
$env:TEST_DATABASE_URL="postgres://postgres:ПАРОЛЬ@localhost:5432/library_test?sslmode=disable"; go test -v ./...
```

## 13. 20 сценарийдің нәтижелері

Жаңа (таза) дерекқорда `postman_collection.json` ретімен орындалды.

| № | Сценарий | Сұраныс | Күтілген | Нәтиже |
|---|---|---|---|---|
| 1 | Сервер жұмысы | `GET /api/health` | 200 | 200, status = UP |
| 2 | PostgreSQL қосылымы | `GET /api/health/db` | 200 | 200, database = UP |
| 3 | Тіркелу | `POST /api/auth/register` | 201 | 201, role = USER |
| 4 | Email қайта тіркеу | `POST /api/auth/register` | 409 | 409 EMAIL_ALREADY_EXISTS |
| 5 | Дұрыс кіру | `POST /api/auth/login` | 200, JWT | 200, token қайтарылды |
| 6 | Қате құпиясөз | `POST /api/auth/login` | 401 | 401 INVALID_CREDENTIALS |
| 7 | Токенсіз | `GET /api/books` | 401 | 401 TOKEN_MISSING |
| 8 | Қате JWT | `GET /api/books` (`Bearer abc.def.ghi`) | 401 | 401 TOKEN_INVALID |
| 9 | Мерзімі өткен JWT | `GET /api/books` | 401 | 401 TOKEN_EXPIRED |
| 10 | USER: кітаптар тізімі | `GET /api/books` | 200 | 200 |
| 11 | USER: кітап құру | `POST /api/books` | 403 | 403 FORBIDDEN |
| 12 | ADMIN: кітап құру | `POST /api/books` | 201 | 201, id = 6 |
| 13 | Кітапты алу | `GET /api/books/6` | 200 | 200 |
| 14 | Жаңарту және жою | `PUT /api/books/6`, `DELETE /api/books/2` | 200 | 200, 200 |
| 15 | Қайта іске қосу | серверді тоқтатып қосу → `GET /api/books/6` | сақталды | 6-кітап жаңартылған күйде, 2-кітап жоқ |
| 16 | Транзакциямен беру | `POST /api/loans` `{bookId:6, readerId:2}` | 201 | 201, availableCopies 3 → 2, лог: COMMIT |
| 17 | ROLLBACK | `POST /api/loans` `{bookId:6, readerId:3}` | өзгермеді | 409 READER_NOT_ACTIVE, availableCopies = 2, лог: ROLLBACK |
| 18 | Соңғы данаға бір мезгілде | `go run ./cmd/demo concurrent-loans -book 5 -n 10` | тек 1 сәтті | 1 × 201, 9 × 409 BOOK_NOT_AVAILABLE |
| 19 | SQL-инъекция | `?author=' OR '1'='1`, login `' OR 1=1 --`, `/api/books/1;DROP TABLE books` | қауіпсіз | 200 `[]`, 401, 400; кесте өзгермеді |
| 20 | Статистика | `GET /api/statistics` | 200 | 200, SQL арқылы есептелген мәндер |
