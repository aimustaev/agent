### Lists API (in-memory, Go)

- Версия API: `/api/v1`
- Формат: `application/json; charset=utf-8`
- Идентификаторы: UUID (v4)
- Дата/время: RFC3339
- `X-Request-Id`: если клиент прислал — отражаем в ответе

Запуск:
```bash
go mod tidy
go run ./cmd/service
# сервис будет на http://localhost:8080
```

Примеры:
```bash
# health
curl -s http://localhost:8080/health

# создать
curl -s -X POST http://localhost:8080/api/v1/lists \
  -H "Content-Type: application/json" \
  -d '{"title":"Дом"}'

# список (с пагинацией)
curl -s "http://localhost:8080/api/v1/lists?limit=20&offset=0" -i

# получить по id
curl -s http://localhost:8080/api/v1/lists/<id>

# обновить title
curl -s -X PATCH http://localhost:8080/api/v1/lists/<id> \
  -H "Content-Type: application/json" \
  -d '{"title":"Домашние дела"}'

# удалить
curl -s -X DELETE http://localhost:8080/api/v1/lists/<id> -i
```


