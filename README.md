# Todo REST API

Простой REST API для управления списком задач на Go с использованием SQLite.

## Возможности

- Создание задачи (POST /api/v1/tasks)
- Получение списка всех задач (GET /api/v1/tasks)
- Получение задачи по ID (GET /api/v1/tasks/{id})
- Обновление задачи (PUT /api/v1/tasks/{id})
- Удаление задачи (DELETE /api/v1/tasks/{id})

## Технологии

- Go 1.25+
- SQLite
- [go-chi/chi](https://github.com/go-chi/chi)
- [go-chi/render](https://github.com/go-chi/render)

## Установка и запуск

1. Клонируйте репозиторий:
   git clone https://github.com/fiwle/todo-api.git
   cd todo-api