# Единый отчёт MkDocs

Этот проект объединяет отчёты ЛР1, ЛР2 и ЛР3 на одном сайте GitHub Pages. Навигация задаётся в `mkdocs.yml`, страницы лежат в `docs/lab1`, `docs/lab2` и `docs/lab3`.

Из этой папки можно проверить сайт локально:

```cmd
python -m mkdocs serve
```

После проверки для публикации всех разделов одним сайтом:

```cmd
python -m mkdocs gh-deploy
```

Сайт открывается по адресу https://queenennie.github.io/ITMO_ICT_WebDevelopment_2026-2027/. Публикация заменяет содержимое ветки `gh-pages` собранным единым сайтом.
