# 📋 Task Tracker REST API (Go)

Полнофункциональный REST API сервис для управления списком задач, разработанный на **Go** с соблюдением принципов **Clean Architecture**.

---

## 🛠 Технологический стек

* **Язык программирования:** Go (Golang)
* **База данных:** SQLite3 (драйвер `modernc.org/sqlite` без CGO)
* **Архитектура:** Clean Architecture / Repository Pattern
* **Документация API:** Swagger / OpenAPI 3.0 (`http-swagger`)
* **Контейнеризация:** Docker & Docker Compose (Multi-stage build)

---

## 🚀 Быстрый запуск

### Вариант 1. Через Docker Compose (Рекомендуемый)

Убедитесь, что у вас запущен Docker Desktop, и выполните команду в терминале:

```bash
docker-compose up --build
