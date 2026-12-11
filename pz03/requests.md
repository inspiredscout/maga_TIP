# Проверочные запросы

Команды для bash, сервер запущен на порту 8080. На новом запуске id первой задачи равен 1.

```sh
curl -i http://localhost:8080/health
curl -i -X POST http://localhost:8080/tasks -H 'Content-Type: application/json' -d '{"title":"Купить молоко"}'
curl -i http://localhost:8080/tasks
curl -i 'http://localhost:8080/tasks?q=Go'
curl -i http://localhost:8080/tasks/1
curl -i -X POST http://localhost:8080/tasks -H 'Content-Type: application/json' -d '{}'
curl -i http://localhost:8080/tasks/abc
curl -i http://localhost:8080/tasks/9999
```

По порядку ожидаются 200, 201, 200, 200, 200, 400, 400 и 404. При фильтре Go список пуст, пока нет подходящей задачи. Дополнительные PATCH и DELETE проверяются в тестах и verification.txt.
