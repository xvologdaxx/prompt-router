# prompt-router

Small Go service that routes prompt requests to named handlers by prefix. It is a learning project around `net/http`, rule files, and longest-prefix matching.

## Behavior

- Loads `prefix=handler` rules from `routes.ini`.
- Matches the longest prefix first, so `/code/review` wins over `/code`.
- Exposes `POST /route` with a JSON prompt.
- Logs each routing decision to stdout.
- Returns `404` when no prefix matches.

## Rules file

```ini
/code=code_handler
/code/review=review_handler
/chat=chat_handler
```

Lines starting with `#` or `;` are ignored. Duplicate prefixes are rejected at startup.

## Run it

```sh
go run . serve --rules routes.ini --addr 127.0.0.1:8080
```

```sh
curl -s http://127.0.0.1:8080/route \
  -H 'content-type: application/json' \
  -d '{"prompt":"/code/review this patch"}'
```

```json
{"handler":"review_handler","prefix":"/code/review"}
```

## Edge cases

- Empty prompts and unknown JSON fields return `400`.
- Requests over 1 MiB are rejected.
- `GET /route` returns `405`; `GET /healthz` returns `200`.

## Tests

```sh
go test ./...
```

Caveat: handlers are names only in this version; prompt processing would sit behind them later.

Source: https://github.com/xvologdaxx/prompt-router
