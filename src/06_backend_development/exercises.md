# Module 06 Exercises

1. Add `DELETE /users/{id}` and `PUT /users/{id}` to the user API.
2. Write a middleware that limits requests to 100/minute per IP.
3. Add request validation: email must contain `@` and name must be 2-50 chars.
4. Implement JWT auth middleware: reject requests without valid Bearer token.
5. Add pagination to `GET /users`: `?page=1&limit=10`.
6. Write integration tests for all endpoints using `net/http/httptest`.
7. Add a `POST /users/login` endpoint returning a JWT.
8. Implement CORS middleware allowing specific origins.
9. Add structured logging with `log/slog`.
10. Write a graceful shutdown handler that waits for in-flight requests.
