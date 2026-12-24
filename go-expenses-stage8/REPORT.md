# Отчёт по этапам (комментарии к работам)
- Stage 1: инициализация Go-модуля, HTTP-сервер net/http.
- Stage 2: SQLite (modernc.org/sqlite), миграции, модель Expense, репозиторий CRUD.
- Stage 3: HTML-шаблоны list/add/edit, обработчики, стили.
- Stage 4: категории (categories, category_id), фильтр по категории/датам.
- Stage 5: авторизация (users, bcrypt, сессии, AuthRequired, getUserID).
- Stage 6: API статистики /api/stats/by-category и by-month, страница /stats.
- Stage 7: /reports + Chart.js (bar + line), fetch к API статистики.
- Stage 8: Docker multi-stage, .dockerignore, docker-compose, запуск контейнера.