# Технический журнал Lab 9

## Исходное состояние

- Upstream — `https://github.com/cloud-ru/evo-ai-agents-labs.git`.
  База `02d78cee13d27d8e75915cfbf0d1f4a32b5dc76f`, ветка `lab9-development`.
- В исходном lab9 были пять расчётных инструментов и пакеты Prometheus
  и OpenTelemetry. Точки входа `cmd/server/main.go` ещё не было.
  Исходные `go test ./...` и `go vet ./...` прошли.
- Для сравнения использован код оригинальной lab1 из того же репозитория.
  Проверки выполнены на Go 1.22.2, Python 3.12.3 и Docker 29.1.3.

## Изменения

- `5cdb811` — `feat(finance): calculate early annuity repayment`.
  Взнос после регулярного платежа, ограничение взноса остатком, режимы
  уменьшения срока и платежа, сводка экономии и таблица погашения.
- `1de9d57` — `feat(mcp): serve six finance tools over Streamable HTTP`.
  Подключены все шесть обработчиков, каталог преобразуется в MCP JSON Schema.
  Добавлены HTTP-обработчики, тесты JSON-RPC, endpoints health и Prometheus.
- `6c91ef0` — `fix(finance): match lab1 rounding at half cents`.
  Целевые тесты и `go test -count=1 ./...` прошли на снимке коммита.
  Лог: `rounding-commit-tests.log`. SHA на GitHub подтверждён после push.
- `1229feb` — `fix(finance): handle loan and deposit calculation boundaries`.
  На снимке коммита прошли `go test -count=1 ./...` и `go vet ./...`.
  Лог: `boundaries-commit-tests.log`. SHA на GitHub подтверждён после push.
- `e325d7e` — `fix(server): restrict local listening and configure OTLP endpoints`.
  На снимке коммита прошли тесты, vet, сборка Docker и HTTP-проверки
  `/health`, `tools/list` и `/metrics`. Лог: `server-commit-tests.log`.
- `1b75e94` — `test(lab9): reproduce MCP parity and benchmarks`.
  Прошли `go test -race -count=1 ./...`, оба бенчмарка и проверки MCP
  локально и в контейнере: 20 сценариев lab1 без расхождений,
  500/500 запросов в нагрузочном прогоне. Лог: `benchmark-commit-tests.log`.

## Проверки и артефакты

Логи находятся в `../evidence/`, отдельно от репозитория и файлов доступа.

| Проверка | Результат | Лог |
| --- | --- | --- |
| `go test ./...` и `go vet ./...` на исходном SHA | Прошли | `upstream-go-baseline.log` |
| `go test -count=1 ./...`, `go vet ./...`, `go test -race -count=1 ./...` | Прошли | `go-test.log`, `go-vet.log`, `go-race.log` |
| Оригинальная lab1, `PYTHONPATH=src python -m pytest test/` | 18 passed | `upstream-lab1-pytest.log` |
| `go run ./cmd/server`, SDK MCP 1.27.0, порт 8000 | 6 инструментов, 20 сценариев lab1, 0 расхождений | `local-verify.log` |
| `docker build -t mai-lab9-mcp-finance-go:verified .` | Образ `90b447aa1dfe` | `docker-build.log` |
| MCP SDK против реального контейнера | 20 сценариев lab1, 0 расхождений. Оба режима досрочного погашения, ошибки по всем шести инструментам, HTTP 200 для `/health` и `/metrics`, три счётчика | `docker-verify.log` |
| Нагрузка через MCP SDK, 500 вызовов `compare_loan_schedules`, параллельность 16 | 500/500, 382,2 запроса/с, p50 28,49 мс, p95 80,61 мс | `docker-verify.log` |

При проверке графиков сравнивались сроки, строки и сводки. Нулевые поля
Go могут отсутствовать в JSON из-за upstream `omitempty`, при сравнении
они учитываются как нули. Точные исходные поля в 20 сценариях совпали
в пределах допуска `1e-8`. Объём кода и benchmark в таблице измеряют
расчётный слой, включая модели и помощник округления, по физическим
строкам `wc -l`. Строки нового шестого инструмента, сервер, тесты и
валидаторы исключены из подсчёта.

| Параметр | Go | Python lab1 |
| --- | --- | --- |
| Расчётный слой для пяти исходных инструментов | 567 строк, типы вынесены в отдельный файл | 373 строки |
| Аннуитет, 36 месяцев, медиана пяти замеров | 1 805 нс/операцию, 3 568 байт, 3 аллокации | 62 352 нс/операцию |
| Типы | Компилятор проверяет аргументы и поля именованных структур. Общая сводка и сравнение частично используют `interface{}` | Аннотации параметров и `Dict[str, Any]`. Проверка входов выполняется во время работы |

Benchmark выполнен на Intel Core i5-12450H с аргументами
`123456.78, 11.4, 36`. Исходные замеры — `benchmark-go.txt` и
`benchmark-python.txt`. Go запускался с `-cpu 1` и автоматическим выбором
числа итераций. Python использовал по 2 000 итераций на выборку.
HTTP, JSON и работа SDK исключены из микробенчмарка. Нагрузочный
результат относится к локальному окружению и этой форме запроса.

## Cloud.ru

Образ `yavorski9varkrasenko.cr.cloud.ru/mai-lab9-mcp-finance-go:1b75e94`
загружен в Artifact Registry. Digest — `sha256:90b447aa1dfefa36cebb6ed54a2d115f82cc99697d4d52e70dbc776479407995`.
Лог push — `../evidence/cloud-registry-push.log`.

## Демонстрация на Render

Сервер доступен на [Render](https://mai-lab9-mcp-finance-go-1b75e94.onrender.com/health).
7 декабря 2026 года проверены `/health`, `/metrics` и все шесть инструментов
через MCP SDK. В 20 сценариях сравнения с Python lab1 расхождений нет.
Для кредита 1200 под 12% с досрочным взносом 250 после первого платежа
режим уменьшения срока дал 10 месяцев и экономию 26,59.
Лог — `../evidence/render-verify.log`.

## Что осталось

Осталось создать MCP-сервер в AI Agents и проверить вызов `early_repayment`.
Порядок действий описан в [инструкции деплоя](lab9-mcp-finance-go/DEPLOY_CLOUD_RU.md).

Годовая доходность в калькуляторе инвестиций использует формулу lab1.
Она приводит отношение итоговой суммы к общей сумме вложений к годовому
значению и не учитывает даты отдельных взносов.
