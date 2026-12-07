# MCP Finance Server (Go)

Лабораторная № 9. MCP-сервер на Go рассчитывает графики кредитов, вкладов и инвестиций.

## Возможности

Сервер предоставляет 6 инструментов:

1. **loan_schedule_annuity** - Расчет аннуитетного кредита
2. **loan_schedule_differential** - Расчет дифференцированного кредита
3. **deposit_schedule_compound** - Расчет вклада с капитализацией
4. **compare_loan_schedules** - Сравнение типов кредитов
5. **investment_calculator** - Калькулятор инвестиций
6. **early_repayment** - Экономия процентов при досрочном погашении аннуитетного кредита

## Демо

Сервер развёрнут на Render. В браузере можно открыть
[проверку состояния](https://mai-lab9-mcp-finance-go-1b75e94.onrender.com/health),
а в MCP-клиенте указать
[адрес сервера](https://mai-lab9-mcp-finance-go-1b75e94.onrender.com/mcp).
После простоя первый запрос может занять больше времени.

## Запуск

Команды выполняются из `lab9-mcp-finance-go`. Для запуска нужен Go 1.21 или новее.

```bash
go run ./cmd/server
```

Вместо локального процесса можно запустить контейнер.

```bash
docker build -t mcp-finance-server-go .
docker run --rm -p 127.0.0.1:8000:8000 mcp-finance-server-go
```

```bash
curl -fsS http://127.0.0.1:8000/health
curl -fsS http://127.0.0.1:8000/metrics
```

### Streamable HTTP

Сервер согласует MCP `2025-06-18` и возвращает JSON по POST на `/mcp`.
Запрос GET на `/mcp` получает HTTP 405. Уведомление `notifications/initialized`
получает HTTP 202. Сервер работает без идентификаторов сессий.
[MCP Streamable HTTP](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports)

```bash
url=http://127.0.0.1:8000/mcp
curl -fsS "$url" -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}'
curl -fsS "$url" -H 'Content-Type: application/json' \
  -H 'MCP-Protocol-Version: 2025-06-18' -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","method":"notifications/initialized"}'
curl -fsS "$url" -H 'Content-Type: application/json' \
  -H 'MCP-Protocol-Version: 2025-06-18' -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"early_repayment","arguments":{"principal":1200,"annual_rate_percent":12,"months":12,"repayment_month":3,"extra_payment":250,"mode":"reduce_term"}}}'
```

`tools/list` публикует схемы параметров. `tools/call` возвращает график и сводку в
`structuredContent`, а также их JSON-представление в текстовом элементе `content`.
При ошибке входных данных известного инструмента клиент получает `isError: true`.

### Досрочное погашение

Досрочный взнос вносится сразу после обычного платежа месяца `repayment_month`
(от 1 до `months - 1`). Проценты за этот месяц уже учтены в обычном платеже,
а взнос уменьшает остаток основного долга и включается в строку этого месяца.
Сумма взноса округляется до копеек и ограничивается остатком. Комиссии и штрафы
в модели отсутствуют. Экономия равна разнице начисленных процентов по исходному
и новому графикам.

- `reduce_term` сохраняет размер регулярного платежа и завершает график при погашении остатка.
- `reduce_payment` пересчитывает регулярный платёж на оставшийся срок. При полном
  погашении график заканчивается в месяц взноса в обоих режимах.

## Переменные окружения

- `PORT` - Порт для запуска сервера (по умолчанию: 8000)
- `BIND_ADDRESS` — `127.0.0.1` при локальном запуске, `0.0.0.0` в образе
- `MCP_ALLOWED_ORIGIN` — явный доверенный Origin, если требуется доступ браузерного клиента
- `OTEL_ENDPOINT` — URL OTLP/HTTP, например `http://localhost:4318/v1/traces`
- `OTEL_SERVICE_NAME` - Имя сервиса для трейсинга (по умолчанию: mcp-finance-server)
- `MAX_PRINCIPAL` - Максимальная сумма кредита/вклада (по умолчанию: 1e9)
- `MAX_CONTRIBUTION` - Максимальный ежемесячный взнос (по умолчанию: 1e8)
- `MAX_MONTHS` - Максимальный срок в месяцах (по умолчанию: 600)
- `MAX_RATE` - Максимальная процентная ставка (по умолчанию: 200)
- `MAX_BALANCE_CAP` - Максимальный баланс (по умолчанию: 1e12)

Подробное описание всех переменных см. в `env_options.json`.

## Метрики

Сервер предоставляет метрики Prometheus:

- `tool_calls_total` - Количество вызовов инструментов (labels: tool_name, status)
- `calculation_errors_total` - Количество ошибок расчетов (labels: tool_name, error_type)
- `api_calls_total` - Вызовы API (labels: service, endpoint, status)

## Тестирование

Запуск тестов:
```bash
go test ./...
go vet ./...
go test -race ./...
```

При запущенном сервере проверьте все инструменты официальным Python MCP SDK
и сравните результаты с исходниками соседнего каталога `lab1-mcp-finance-lab`.

```bash
python3 -m venv /tmp/lab9-mcp-check
/tmp/lab9-mcp-check/bin/python -m pip install mcp==1.27.0
/tmp/lab9-mcp-check/bin/python scripts/verify.py --requests 500 --concurrency 16
go test ./internal/calculations -run '^$' -bench '^BenchmarkAnnuity36Months$' -benchmem -count 5 -cpu 1
python3 scripts/verify.py --benchmark
```

Для развёртывания используйте [инструкцию Cloud.ru AI Agents](DEPLOY_CLOUD_RU.md).

## Лицензия

MIT

## Автор

ermadatov@cloud.ru
