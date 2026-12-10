# План реализации

Черновик для самостоятельной доработки. Исходный шаблон: https://github.com/intamyuto/go-orders.

- [ ] Repository: хранение в порядке создания, ID, ErrOrderNotFound, mutex и копирование срезов.
- [ ] Service: непустые items/name, положительные quantity/price, расчёт total_price с проверкой переполнения, new и начальная история.
- [ ] Service: GetByID, List, History; переходы new → processing/cancelled, processing → completed/cancelled; конечные статусы неизменяемы. Синхронизировать read-modify-write при смене статуса.
- [ ] Handler: пять заглушек заменить отдельными обработчиками; строгий JSON, числовой ID, единый error/code, 400/404/409/500.
- [ ] Middleware: request_id, method, path, status, duration, recovery с безопасным JSON 500.
- [ ] Swagger: описать все шесть маршрутов, схемы и ошибки; подключить UI и сохранить документацию.
- [ ] Unit tests: table-driven, testing + testify, подмена repository; позитивное создание, пустые позиции/название, нулевые и отрицательные quantity/price, стоимость, чтение существующего/отсутствующего, список, разрешённые/запрещённые переходы, конечные статусы, история и её порядок.
- [ ] README: описать фактическое решение, команды и ограничения.

## Проверки

Из hm10:

```sh
go mod tidy
go test ./...
go test ./internal/service/... -cover
go test -race ./...
go vet ./...
go build ./...
```

Цель: покрытие service >=80%. Интеграционные и HTTP-тесты необязательны. Пока это исходный шаблон, не готовое решение.
