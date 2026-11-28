# go-url-shortener

A tiny in-memory URL shortener HTTP server in Go using only the standard library. POST /shorten with {"url": "https://..."}, then visit /<code>. Data is lost on restart.

This is a practice project I wrote while learning. It is not production code and was not part of any job or team project.

## Run

```
go run . # then: curl -X POST localhost:8080/shorten -d '{"url":"https://example.com"}'
```

## Test

```
go test ./...
```
