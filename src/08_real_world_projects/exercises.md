# Module 08 Exercises

## Project 1 — CLI Todo
1. Implement `todo add`, `todo list`, `todo done`, `todo delete`
2. Persist to `~/.todo.json`
3. Add `todo list --pending` and `todo list --done` filters

## Project 2 — URL Shortener
4. Add custom alias: `POST /shorten {"url":"...","alias":"my-link"}`
5. Add expiry: `{"url":"...","expires_in":3600}` — expired links return 410 Gone
6. Add `GET /stats` for global stats: total links, total visits

## Project 3 — File Upload
7. Implement `POST /upload` with 10MB limit
8. Return file metadata: name, size, content-type, id
9. Implement `GET /files/{id}` with proper Content-Type header

## Project 4 — Chat Server
10. Implement WebSocket hub with broadcast
11. Add username support: first message sets username
12. Add join/leave notifications to room

## Project 5 — Microservices
13. Build user-service with in-memory store
14. Build post-service that references user IDs
15. Build gateway that routes `/users/*` and `/posts/*`
