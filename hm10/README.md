# Текущий контроль № 1: backend-сервис заказов

REST API заказов на Go 1.22, chi и in-memory хранилище. Проект изолирован в hm10 и основан на шаблоне https://github.com/intamyuto/go-orders.

## Запуск

```sh
cd hm10
go mod download
go run ./cmd/api
```

По умолчанию порт 8080, можно изменить через HTTP_ADDR. Swagger UI: http://localhost:8080/swagger/index.html (ресурсы встроены в приложение, интернет при запуске не нужен). JSON-спецификация: /swagger/openapi.json.

## API

| Метод | Путь | Ответ |
|---|---|---|
| GET | /health | 200 |
| POST | /api/v1/orders | 201 |
| GET | /api/v1/orders | 200 |
| GET | /api/v1/orders/{id} | 200 |
| PATCH | /api/v1/orders/{id}/status | 200 |
| GET | /api/v1/orders/{id}/history | 200 |

```sh
curl -X POST http://localhost:8080/api/v1/orders -H 'Content-Type: application/json' -d '{"items":[{"name":"Keyboard","quantity":2,"price":50000}]}'
curl -X PATCH http://localhost:8080/api/v1/orders/1/status -H 'Content-Type: application/json' -d '{"status":"processing"}'
curl http://localhost:8080/api/v1/orders/1/history
```

Цена — целое число в минимальных денежных единицах. Сумма вычисляется сервером с проверкой переполнения. Начальный статус new включается в историю; допустимы new → processing/cancelled, processing → completed/cancelled. Конечные статусы неизменяемы.

Ошибки имеют JSON-поля error и code: 400 (валидация), 404 (заказ отсутствует), 409 (переход запрещён), 500 (внутренняя ошибка без деталей).

## Архитектура

cmd/api связывает handler → service → order.Repository → memory. Бизнес-слой не зависит от реализации хранилища. Хранилище защищено RWMutex и копирует срезы; сервис сериализует изменения статуса. Данные теряются при перезапуске. Middleware пишет method, path, status, duration, request_id в slog и восстанавливается после паники.

## Проверки

```sh
go test ./...
go test ./internal/service/... -cover
go test -race ./...
go vet ./...
go build ./...
```

Тесты используют testing и testify/require, fake repository и таблицы сценариев. Дополнительные HTTP-тесты проверяют маршруты, ошибки, историю, recovery и доступность документации. CI для hm10 проверяет сборку, тесты и порог покрытия service 80%. Фактический результат см. в GitHub Actions.

Swagger 2.0 JSON включён в репозиторий. Для повторной генерации из аннотаций выполните `make swagger`. После генерации перезапустите сервер. Черновик подготовлен с помощью AI; перед сдачей необходимо самостоятельно проверить и разобраться в решении, соблюдая требования курса.
