# Развёртывание в Cloud.ru AI Agents

Нужен проект Cloud.ru с доступом к Artifact Registry и AI Agents.
Контейнер проверен локально. В Cloud.ru сервер пока не развёрнут.

## Подготовка образа

Из каталога `lab9-mcp-finance-go` соберите образ и запустите контейнер.

```bash
image_tag="$(git rev-parse --short HEAD)"
docker build --platform linux/amd64 -t "mai-lab9-mcp-finance-go:${image_tag}" .
docker run --rm -p 127.0.0.1:8000:8000 "mai-lab9-mcp-finance-go:${image_tag}"
```

В отдельном терминале выполните `curl -fsS http://127.0.0.1:8000/health` и
`python scripts/verify.py` из окружения с MCP SDK. Для однозначного тега
собирайте выпуск из проверенного коммита с чистым рабочим деревом.

## Artifact Registry и AI Agents

1. Возьмите URI приватного реестра из Cloud.ru и авторизуйте Docker по инструкции
   платформы. Используйте хранилище учётных данных Docker.
   [Руководство по финансовому MCP из Docker-образа](https://cloud.ru/docs/ai-agents/ug/topics/tutorials__credit-fromdocker)
2. Пометьте и отправьте образ. Замените
   `<registry>` на имя реестра.

   ```bash
   image_uri="<registry>.cr.cloud.ru/mai-lab9-mcp-finance-go:${image_tag}"
   docker tag "mai-lab9-mcp-finance-go:${image_tag}" "$image_uri"
   docker push "$image_uri"
   ```
3. В AI Factory → AI Agents → MCP-серверы создайте сервер из Artifact Registry.
   Выберите отправленный образ, порт контейнера `8000` и путь `/mcp`, если
   мастер запрашивает путь. По умолчанию образ слушает `0.0.0.0:8000`. Укажите
   допустимую конфигурацию и масштабирование в пределах согласованного бюджета.
   Для публичного URL включите аутентификацию на стороне платформы.
   [Создание MCP-сервера](https://cloud.ru/docs/ai-agents/ug/topics/guides__create-mcp-server)
4. После перехода сервера в рабочий статус выполните вызов `early_repayment`
   на вкладке тестирования. Проверьте обнаружение шести инструментов, выбор
   режима и итоговую строку графика. Проверьте журналы платформы. Для
   внутреннего мониторинга контейнер предоставляет `/health` и `/metrics`.
   [Тестирование MCP-сервера](https://cloud.ru/docs/ai-agents/ug/topics/guides__chat-mcp-server)
