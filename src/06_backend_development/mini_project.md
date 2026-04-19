# Mini Project: REST API — Notes Service

## Goal
A complete CRUD REST API for notes with auth.

## Endpoints
```
POST   /auth/register
POST   /auth/login
GET    /notes            (auth required)
POST   /notes            (auth required)
GET    /notes/{id}       (auth required, owner only)
DELETE /notes/{id}       (auth required, owner only)
```

## Architecture
```
notes-api/
├── main.go
├── handler/
│   ├── auth.go
│   └── notes.go
├── middleware/
│   └── auth.go
├── store/
│   └── memory.go
└── model/
    └── types.go
```

## Data Model
```go
type User struct { ID, Name, Email, PasswordHash string }
type Note struct { ID, UserID, Title, Body string; CreatedAt time.Time }
```

## Steps
1. Build user registration (hash password with bcrypt)
2. Build login (verify password, return JWT)
3. Build notes CRUD with ownership checks
4. Add JWT middleware to protect routes
5. Test all endpoints with curl
