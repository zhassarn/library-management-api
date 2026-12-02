# Library Management API

Go тілінде стандартты кітапханамен (`net/http`, `encoding/json`) жазылған кітапхананы басқару REST API.
Деректер базасы қолданылмайды — барлық деректер жедел жадта `map` және `slice` арқылы сақталады.

## Іске қосу

Талап: Go 1.22 немесе жаңарақ.

```bash
go run ./cmd/server
```

Сервер `http://localhost:8080` портында іске қосылады. Іске қосылғанда 5 кітап, 3 оқырман және 4 берілім (біреуі мерзімі өткен) автоматты түрде жүктеледі.

**Swagger UI:** http://localhost:8080/swagger/ (түбір `/` осы бетке бағыттайды). OpenAPI спецификациясы: http://localhost:8080/swagger/openapi.json. Swagger-де әр endpoint-ті ашып, **Try it out → Execute** арқылы тікелей тексеруге болады.

Тексеру:

```bash
go build ./...
go vet ./...
go test ./...
```

Postman үшін дайын коллекция: `postman_collection.json` (15 сценарий ретімен, серверді жаңа іске қосқаннан кейін орындау керек).

## Архитектура

```
library-management-api/
├── cmd/server/main.go            HTTP-серверді іске қосу (порт 8080)
├── internal/
│   ├── models/                   Book, Reader, Loan, Statistics құрылымдары
│   ├── storage/memory.go         map-тағы сақтау орны + sync.RWMutex + бастапқы деректер
│   ├── services/                 бизнес-логика, валидация, бизнес-ережелер, статистика
│   ├── handlers/                 HTTP-өңдегіштер (JSON оқу/жазу)
│   ├── middleware/logging.go     логтау және panic-тен қорғау (Recovery)
│   ├── response/response.go      бірыңғай жауап форматы
│   ├── docs/                     OpenAPI 3.0 спецификациясы және Swagger UI беті
│   └── router/router.go          http.ServeMux маршруттары, 404/405 өңдеу
├── postman_collection.json
├── go.mod
└── README.md
```

Сұраныс жолы: `Logging → Recovery → Router (ServeMux) → Handler → Service → Storage`.

- **handlers** тек HTTP-мен жұмыс істейді: path/query параметрлерін, JSON денесін оқиды және жауап қайтарады.
- **services** бизнес-ережелерді тексереді және `*AppError` (HTTP-код + қате коды + хабарлама) қайтарады.
- **storage** деректерді сақтайды; ортақ `map`-тарға қолжетімділік `sync.RWMutex` арқылы қорғалған (оқу — `RLock`, жазу — `Lock`).

## Endpoints (19)

| Әдіс | Endpoint | Сипаттама | Сәтті код |
|---|---|---|---|
| GET | /api/books | Барлық кітаптар | 200 |
| GET | /api/books/{id} | Кітапты алу | 200 |
| POST | /api/books | Кітап қосу | 201 |
| PUT | /api/books/{id} | Кітапты жаңарту | 200 |
| DELETE | /api/books/{id} | Кітапты жою | 200 |
| GET | /api/books/search | Сүзгі: `title`, `author`, `genre`, `year` | 200 |
| GET | /api/readers | Барлық оқырмандар (`?name=` — аты бойынша іздеу) | 200 |
| GET | /api/readers/{id} | Оқырманды алу | 200 |
| POST | /api/readers | Оқырманды тіркеу | 201 |
| PUT | /api/readers/{id} | Оқырманды жаңарту | 200 |
| DELETE | /api/readers/{id} | Оқырманды жою | 200 |
| GET | /api/readers/{id}/loans | Оқырманның берілім тарихы | 200 |
| GET | /api/loans | Барлық берілімдер | 200 |
| GET | /api/loans/{id} | Берілімді алу | 200 |
| POST | /api/loans | Кітап беру | 201 |
| PUT | /api/loans/{id}/return | Кітапты қайтару | 200 |
| GET | /api/loans/active | Белсенді берілімдер | 200 |
| GET | /api/statistics | Кітапхана статистикасы | 200 |

Белгісіз маршрут → `404 ROUTE_NOT_FOUND`, қолдау көрсетілмейтін әдіс → `405 METHOD_NOT_ALLOWED` (`Allow` тақырыбымен).

## Жауап форматы

Сәтті:

```json
{
  "statusCode": 201,
  "isSuccess": true,
  "result": { "id": 6, "title": "Learning Go", "author": "Jon Bodner", "year": 2021, "genre": "IT", "totalCopies": 2, "availableCopies": 2 },
  "errorCode": null,
  "errorMessage": null
}
```

Қате:

```json
{
  "statusCode": 409,
  "isSuccess": false,
  "result": null,
  "errorCode": "BOOK_NOT_AVAILABLE",
  "errorMessage": "Кітаптың қолжетімді даналары жоқ"
}
```

## JSON сұраныс мысалдары

`POST /api/books`
```json
{ "title": "Learning Go", "author": "Jon Bodner", "year": 2021, "genre": "IT", "totalCopies": 2 }
```

`POST /api/readers` (`isActive` берілмесе — `true`)
```json
{ "firstName": "Дана", "lastName": "Әбілқызы", "email": "dana@mail.kz", "age": 19 }
```

`POST /api/loans` (`days` міндетті емес, әдепкі 14, ең көбі 60)
```json
{ "bookId": 5, "readerId": 4, "days": 14 }
```

## Бизнес-ережелер және қате кодтары

| Ереже | Код | errorCode |
|---|---|---|
| Жоқ кітапты беруге болмайды | 404 | BOOK_NOT_FOUND |
| Жоқ оқырманға беруге болмайды | 404 | READER_NOT_FOUND |
| Белсенді емес оқырманға беруге болмайды | 409 | READER_NOT_ACTIVE |
| `AvailableCopies == 0` болса беруге болмайды | 409 | BOOK_NOT_AVAILABLE |
| Беру кезінде `AvailableCopies` 1-ге азаяды, қайтарғанда 1-ге артады | — | — |
| Қайтарылған кітапты қайта қайтаруға болмайды | 409 | LOAN_ALREADY_RETURNED |
| Бір оқырманда 5-тен артық белсенді берілім болмайды | 409 | LOAN_LIMIT_EXCEEDED |
| Белсенді берілімі бар кітапты/оқырманды жоюға болмайды | 409 | BOOK_HAS_ACTIVE_LOANS / READER_HAS_ACTIVE_LOANS |
| Email бірегей болуы керек | 409 | EMAIL_ALREADY_EXISTS |
| Қате JSON / бос дене / белгісіз өріс | 400 | INVALID_JSON |
| Міндетті өріс жоқ немесе мәні қате | 400 | VALIDATION_ERROR |
| `{id}` сан емес | 400 | INVALID_ID |
| Күтпеген қате (panic) | 500 | INTERNAL_ERROR |

## Go механизмдерінің қолданылуы

| Механизм | Қай жерде |
|---|---|
| `int`, `string`, `bool`, `float64` | модельдер; `AvailabilityPercent` — `float64` (`services/loan_service.go`) |
| `if/else`, `switch` | `validateBook` ішінде `switch`, барлық валидация мен ережелерде `if` |
| `for` циклдары | `filterBooks`, `countActiveLoansByReader`, `LoansPerMonth`, `topBooks`, статистика |
| `struct` | `models/book.go`, `reader.go`, `loan.go`, `services.AppError`, `storage.MemoryStorage` |
| `const` | `MaxActiveLoans = 5`, `DefaultLoanDays`, `MaxLoanDays`, `TopBooksLimit`, `MinBookYear`, `MinReaderAge`, `serverAddr` |
| `map[int]Book`, `map[int]Reader`, `map[int]Loan` | `storage/memory.go` — деректерді ID бойынша сақтау |
| `[]Book`, `[]Reader`, `[]Loan` | тізімдер, сүзгі нәтижелері (`filterBooks`, `sortedBooks`, `GetActive`) |
| `[12]int` | `LoansPerMonth` — айлар бойынша берілім саны; `[12]string monthNames` |
| Функциялар (10+) | `findBook`, `findReader`, `findLoan`, `validateBook`, `validateReader`, `validateLoanInput`, `IsValidEmail`, `emailExists`, `matchesBook`, `filterBooks`, `containsFold`, `countActiveLoansByBook`, `countActiveLoansByReader`, `decreaseCopies`, `increaseCopies`, `markReturned`, `IsOverdue`, `AvailabilityPercent`, `LoansPerMonth`, `monthStats`, `topBooks`, `applyBookInput`, `applyReaderInput` |
| Көрсеткіштер | `decreaseCopies(*Book)`, `increaseCopies(*Book)`, `markReturned(*Loan, ...)`, `applyBookInput(*Book, ...)`, `applyReaderInput(*Reader, ...)`, `*time.Time ReturnedAt`, `*bool IsActive` (енгізуде) |
| Бірнеше қайтарылатын мән | `findBook(...) (*Book, error)`, `Borrow(...) (*Loan, error)`, `validateLoanInput(...) (int, error)`, `parseID(...) (int, bool)` |
| `error` | `services.AppError` типі `error` интерфейсін іске асырады; `response.FromError` оны HTTP-жауапқа айналдырады |
| Маршрутизация | `router/router.go` — `http.ServeMux`, `"GET /api/books/{id}"` үлгілері, `r.PathValue("id")`, query-параметрлер `r.URL.Query()` |
| Middleware | `middleware.Logging` (әдіс, жол, статус, өлшем, уақыт), `middleware.Recovery` (panic → 500) |
| Синхрондау | `storage.MemoryStorage.Mu sync.RWMutex`; беру/қайтару бір `Lock` ішінде атомарлы орындалады |

## Тесттер

`go test ./...` — 15 тест:

- `internal/services/services_test.go` — кітап валидациясы, іздеу, email қайталануы, беру/қайтару, беру ережелері, 5 белсенді берілім шегі, белсенді берілімі бар кітапты жою, статистика функциялары, статистика.
- `internal/router/router_test.go` (`net/http/httptest`) — `GET /api/books`, `POST /api/books`, қате JSON (400), беру қақтығысы (409), 404/405/400 маршрутизация қателері, бір мезгілдегі (конкурентті) 10 сұраныс кезінде тек 3 дананың берілуі.

## 15 сценарий нәтижелері

Сервер жаңа іске қосылғаннан кейін ретімен орындалады (`postman_collection.json`).

| № | Сұраныс | Күтілген | Нәтиже |
|---|---|---|---|
| 1 | `GET /api/books` | 200 | 200, 5 кітап |
| 2 | `POST /api/books` | 201 | 201, id = 6 |
| 3 | `GET /api/books/6` | 200 | 200 |
| 4 | `PUT /api/books/6` | 200 | 200, totalCopies = 3 |
| 5 | `GET /api/books/search?author=Martin&genre=IT` | 200 | 200, 2 кітап |
| 6 | `POST /api/readers` | 201 | 201, id = 4 |
| 7 | `POST /api/readers` (сол email) | 409 | 409 EMAIL_ALREADY_EXISTS |
| 8 | `POST /api/loans` `{bookId:5, readerId:4}` | 201 | 201, id = 5 |
| 9 | `POST /api/loans` `{bookId:5, readerId:1}` | 409 | 409 BOOK_NOT_AVAILABLE |
| 10 | `POST /api/loans` `{bookId:1, readerId:999}` | 404 | 404 READER_NOT_FOUND |
| 11 | `PUT /api/loans/5/return` | 200 | 200, isReturned = true |
| 12 | `PUT /api/loans/5/return` | 409 | 409 LOAN_ALREADY_RETURNED |
| 13 | `GET /api/readers/4/loans` | 200 | 200, 1 берілім |
| 14 | `GET /api/statistics` | 200 | 200, есептелген мәндер |
| 15 | `POST /api/books` `{"title": "Bad",` | 400 | 400 INVALID_JSON |
