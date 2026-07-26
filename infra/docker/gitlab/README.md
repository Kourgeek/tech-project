# GitLab — Docker Compose

## Требования

- Docker Engine 20.10+
- Docker Compose v2
- 8 GB RAM свободно
- 2 CPU ядра
- 40 GB дискового пространства

## Запуск

```bash
docker compose up -d
```

## Доступ

URL: http://localhost:8929

SSH: git@gitlab.local:8922

## Первоначальная настройка

1. Дождаться 2-3 минут инициализации
2. Открыть http://localhost:8929
3. Войти как `root`
4. Установить новый пароль
5. Создать группу `workspace`
6. Создать проект `project-root`
7. Сгенерировать Personal Access Token:
   - User Settings → Access Tokens
   - Scopes: `api`, `read_repository`, `write_repository`

## Остановка

```bash
docker compose down
```

## Очистка данных

```bash
docker compose down -v
```
