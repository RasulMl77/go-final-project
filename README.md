# Планировщик задач (Go Final Project)

## Описание проекта

Это веб-планировщик задач с фронтендом и HTTP API.

Приложение позволяет:
- создавать задачи;
- редактировать задачи;
- удалять задачи;
- отмечать задачи выполненными;
- работать с периодическими правилами повторения;
- фильтровать список задач;
- защищать API паролем (через JWT и cookie).

Фронтенд находится в директории `web`, серверная часть — в `pkg`.

## Выполненные задания со звёздочкой

- Поддержка расширенных правил повторения в `NextDate` (`w`, `m`, специальные дни месяца).
- Поддержка аутентификации по паролю `TODO_PASSWORD` с JWT.
- Сборка и запуск приложения в Docker.

## Локальный запуск

### 1) Требования

- Go (рекомендуется версия, совместимая с `go.mod`).
- SQLite-файл создаётся автоматически при первом запуске.

### 2) Переменные окружения

Поддерживаются:
- `TODO_PORT` — порт веб-сервера (по умолчанию `7540`);
- `TODO_DBFILE` — путь к SQLite-файлу БД (по умолчанию `scheduler.db`);
- `TODO_PASSWORD` — пароль для входа (если пустой, аутентификация отключена).

Пример для PowerShell:

```powershell
$env:TODO_PORT = "7540"
$env:TODO_DBFILE = "scheduler.db"
$env:TODO_PASSWORD = "12345"
```

### 3) Запуск сервера

```powershell
go run .
```

После запуска откройте в браузере:
- `http://localhost:7540` — главная страница;
- `http://localhost:7540/login.html` — страница входа (если включён пароль).

## Запуск тестов

Основной запуск:

```powershell
go test ./tests
```

Параметры в `tests/settings.go`:
- `Port` — порт сервера (обычно `7540`);
- `DBFile` — путь к тестовой/рабочей БД (по умолчанию `../scheduler.db`);
- `FullNextDate` — `true`, если реализованы расширенные сценарии `NextDate`;
- `Search` — `true`, если реализован поиск в `/api/tasks`;
- `Token` — JWT-токен для тестов с аутентификацией.

### Как получить `Token` для `tests/settings.go`

Если задан `TODO_PASSWORD`, получите токен через `/api/signin` и вставьте его в `tests/settings.go`:

```powershell
$body = @{ password = $env:TODO_PASSWORD } | ConvertTo-Json
$resp = Invoke-RestMethod -Method Post -Uri "http://localhost:7540/api/signin" -ContentType "application/json" -Body $body
$resp.token
```

Затем:

```go
var Token = `вставьте_сюда_токен`
```

## Docker

В проекте есть `Dockerfile` для сборки образа.

### Сборка

```powershell
docker build -t go-final-scheduler .
```

### Запуск

Пример запуска контейнера с хранением SQLite на хосте Windows:

```powershell
docker run --rm -p 7540:7540 `
  -e TODO_PORT=7540 `
  -e TODO_DBFILE=/data/scheduler.db `
  -e TODO_PASSWORD=12345 `
  -v C:\scheduler-data:/data `
  go-final-scheduler
```

После запуска приложение доступно по адресу:
- `http://localhost:7540`