# SubTrack

REST API для управління підписками та білінгом. Написаний на Go зі стандартною бібліотекою `net/http` (роутер — `chi`), PostgreSQL через `database/sql`.

## Архітектура

```
cmd/server        точка входу, wiring залежностей
internal/config   конфігурація з .env / змінних середовища
internal/model    доменні типи + явні error-типи
internal/repository  доступ до PostgreSQL
internal/service     бізнес-логіка (retry, купони, статистика)
internal/handler     HTTP-шар
internal/database    підключення до бази
migrations        SQL-міграції
```

Потік залежностей: `handler → service → repository`. Сервіси залежать від інтерфейсів репозиторіїв, оголошених у пакеті `service`, тому бізнес-логіка тестується з in-memory фейками. Час (`Clock`) і симуляція оплати (`Charger`) також винесені за інтерфейси.

## Запуск через Docker (найпростіше)

```bash
make up          # docker compose up --build
```

Піднімає PostgreSQL + API. Схема бази застосовується автоматично: файл `migrations/0001_init.up.sql` змонтований у `/docker-entrypoint-initdb.d/` і виконується при першій ініціалізації тому. API стартує лише після healthcheck бази. Зупинити й прибрати том:

```bash
make down        # docker compose down -v
```

## Запуск локально

```bash
cp .env.example .env
createdb subtrack
make migrate-up DATABASE_URL="postgres://localhost:5432/subtrack?sslmode=disable"
go mod tidy
make run
```

## Конфігурація

| Змінна                  | Опис                                                      | За замовчуванням |
|-------------------------|-----------------------------------------------------------|------------------|
| `HTTP_ADDR`             | адреса HTTP-сервера                                       | `:8080`          |
| `DATABASE_URL`          | рядок підключення до PostgreSQL                           | —                |
| `RETRY_INTERVAL`        | інтервал між повторними спробами оплати                   | `24h`            |
| `PAYMENT_FORCE_SUCCESS` | `true`/`false` — фіксує результат оплати; порожнє = рандом | порожнє          |

`PAYMENT_FORCE_SUCCESS` дозволяє прискорено симулювати сценарії: `false` — щоб пройти всі 3 невдалі спроби й побачити скасування підписки, `true` — щоб перевірити успішну оплату.

## Ендпоінти

| Метод | Шлях                                    | Опис                          |
|-------|-----------------------------------------|-------------------------------|
| POST  | `/plans`                                | створити тарифний план        |
| GET   | `/plans`                                | список планів                 |
| POST  | `/subscribers`                          | створити користувача          |
| POST  | `/subscriptions`                        | оформити підписку             |
| GET   | `/subscriptions/{id}`                   | отримати підписку             |
| POST  | `/payments/{subscription_id}/charge`    | провести оплату (+ купон)     |
| POST  | `/coupons`                              | створити купон                |
| POST  | `/coupons/apply`                        | розрахувати знижку            |
| GET   | `/stats?from=&to=`                      | дохід, активні підписки, фейли |

Суми зберігаються в центах (`*_cents`) як цілі числа, щоб уникнути похибок float.

## Логіка платежів та retry

- Оплата симулюється `Charger`-ом (рандом або фіксований результат).
- Успіх → підписка `active`, платіж `succeeded`.
- Невдача (спроби 1–2) → підписка `past_due`, планується `next_retry_at = now + RETRY_INTERVAL`.
- Невдача на 3-й спробі → підписка `canceled`.
- Кожен новий `charge` для підписки з невдалою останньою спробою збільшує номер спроби; після 3-ї повертається `max payment attempts reached`.
- Успішна оплата починає новий цикл білінгу (лічильник спроб скидається).

## Приклади

```bash
curl -X POST localhost:8080/plans \
  -d '{"name":"Pro","price_cents":1999,"period":"monthly"}'

curl -X POST localhost:8080/subscribers \
  -d '{"email":"user@example.com","full_name":"Jane Doe"}'

curl -X POST localhost:8080/subscriptions \
  -d '{"subscriber_id":"<id>","plan_id":"<id>"}'

curl -X POST localhost:8080/payments/<subscription_id>/charge \
  -d '{"coupon_code":"SAVE20"}'

curl "localhost:8080/stats?from=2026-08-01T00:00:00Z&to=2026-09-01T00:00:00Z"
```

## Тести

Unit-тести сервісного шару (retry-політика та купони) не потребують бази:

```bash
make test
```

Інтеграційні тести піднімають реальний HTTP-сервер із PostgreSQL. Вони пропускаються, якщо не задано `TEST_DATABASE_URL`:

```bash
TEST_DATABASE_URL="postgres://localhost:5432/subtrack_test?sslmode=disable" \
  go test ./internal/handler -v
```
