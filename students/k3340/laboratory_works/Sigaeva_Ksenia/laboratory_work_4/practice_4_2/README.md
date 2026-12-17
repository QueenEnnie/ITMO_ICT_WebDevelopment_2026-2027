# Практика 4.2 — Vue.js

Отдельное учебное приложение: компонент `/hi`, маршрутизация, список воинов,
форма создания, передача данных через `props`, событие `created` и запросы
GET/POST. Учебный API в `backend.py` хранит записи в памяти до остановки сервера.

Из этой папки запустите в двух терминалах:

```powershell
python backend.py
```

```powershell
npm install
npm run dev
```

Откройте `http://localhost:5173/hi`, затем
`http://localhost:5173/warriors`. Создайте воина: форма отправит POST,
а список обновится через GET. Для проверки сборки: `npm run build`.

Практика 4.1 пропущена согласно заданию. CORS для основного Go API
настроен в `laboratory_work_3/internal/handlers/cors.go`.
