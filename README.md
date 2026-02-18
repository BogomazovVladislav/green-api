## Проект GREEN-API demo (Go gRPC + Node + HTML)

Пример реализации тестового задания: HTML-страница для работы с методами GREEN-API через backend на Node.js и gRPC-сервис на Go.

### Структура репозитория

- `whatsapp-go` — gRPC-сервис на Go, который ходит во внешний GREEN-API.
  - `cmd/server/main.go` — точка входа gRPC-сервера (порт `:9000`).
  - `internal/grpc/server.go` — реализация gRPC-методов (`GetSettings`, `GetStateInstance`, `SendMessage`, `SendFileByUrl`).
  - `internal/infrastructure/http/greenapi/client.go` — HTTP-клиент к GREEN-API.
  - `internal/infrastructure/config/config.go` — загрузка конфигурации (переменная `API_URL`).
  - `proto/whatsapp.proto` и сгенерированные файлы `whatsapp.pb.go`, `whatsapp_grpc.pb.go` — protobuf‑контракт gRPC-сервиса.
- `whatsapp-node`
  - `backend/server.js` — HTTP backend на Node.js (порт `:3000`), который:
    - отдает статику `frontend` (HTML/JS),
    - проксирует HTTP-запросы `/api/v1/*` в gRPC‑сервис на Go.
  - `backend/package.json` — зависимости Node backend'а.
  - `frontend/index.html` — HTML-страница с формой и кнопками методов GREEN-API.
  - `frontend/script.js` — JS-логика (сбор данных формы, запросы к `/api/v1/*`, вывод ответа).
- `docker-compose.yml` — запуск всего проекта через Docker (Go + Node).

### Как пользоваться страницей

1. В личном кабинете GREEN-API:
   - создайте новый инстанс,
   - отсканируйте QR-код и подключите свой WhatsApp-номер.
2. Откройте в браузере `http://localhost:3000`.
3. Введите `idInstance` и `ApiTokenInstance` в соответствующие поля.
4. Используйте кнопки:
   - `getSettings` — получить настройки инстанса,
   - `getStateInstance` — получить состояние инстанса,
   - `SendMessage` — отправить текстовое сообщение (указать телефон и текст),
   - `SendFileByUrl` — отправить файл по URL (телефон, URL файла, имя файла).
5. Ответы методов будут отображаться в правом блоке страницы в виде JSON (только для чтения).

