To test this run this command

```cmd
go run .\examples\post\.
```

```cmd
  curl -i -X POST "http://localhost:8080/post/user" -H "Content-Type: application/json" -d "{\"id\":1,\"name\":\"Bob\"}"
```

