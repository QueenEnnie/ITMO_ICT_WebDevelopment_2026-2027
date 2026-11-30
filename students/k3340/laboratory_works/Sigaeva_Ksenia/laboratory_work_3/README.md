# ЛР3 — распределение газет

Сигаева Ксения, K3340, номер в журнале 26.

Тема: **Распределение газет по почтовым отделениям (вариант 6)**.

Стек: Go и PostgreSQL

## Запуск

Перед запуском выполните `migrations/001_init.sql` в отдельной базе PostgreSQL и задайте `DATABASE_URL` в текущем терминале. Для CMD:

```cmd
set "DATABASE_URL=postgres://newspaper_app:YOUR_PASSWORD@localhost:5432/newspaper_distribution?sslmode=disable"
```

Для PowerShell:

```powershell
$env:DATABASE_URL = 'postgres://newspaper_app:YOUR_PASSWORD@localhost:5432/newspaper_distribution?sslmode=disable'
```

Замените `YOUR_PASSWORD` своим паролем. Специальные символы пароля в URL нужно кодировать. Из каталога `laboratory_work_3` (Go 1.25 или новее):

```text
go run ./cmd/app
```

Далее можно открыть `http://127.0.0.1:8080/api/health`: ответ `{"status":"ok"}` означает, что сервер и БД доступны. Если БД недоступна при запуске, сервер завершается с ошибкой, если связь пропала позже - маршрут отвечает HTTP 503. Адрес сервера можно изменить переменной окружения `HTTP_ADDR`. Остановка — Ctrl+C.

`cmd/app/main.go` запускает сервер; `internal/handlers/router.go` определяет маршруты и обработчики. Структура БД описана в [модели данных](docs/model.md).

- [Схема данных и ограничения](docs/model.md)
- [Проект API и соответствие требованиям](docs/api.md)
