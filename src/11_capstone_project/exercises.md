# Capstone Extensions

Extend the TaskFlow API with:

1. Add `Task` CRUD: `POST /projects/{id}/tasks`, `PATCH /tasks/{id}`, `DELETE /tasks/{id}`
2. Add task status transitions: todo → in_progress → done
3. Replace simple token with real JWT using `golang-jwt/jwt/v5`
4. Replace password storage with bcrypt (`golang.org/x/crypto/bcrypt`)
5. Add pagination to list endpoints
6. Add `GET /me` endpoint returning current user info
7. Add project membership: invite users to projects
8. Write integration tests for all endpoints
9. Add config validation: panic on startup if JWT_SECRET is < 32 chars in production
10. Add `/_metrics` endpoint returning: total requests, avg latency, error rate
