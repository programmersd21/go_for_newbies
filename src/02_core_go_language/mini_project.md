# Mini Project: Config Loader

## Goal
Build a config system that loads from environment variables with fallback defaults.

## Features
- Load config from environment
- Validate required fields
- Return typed config struct
- Wrap and expose errors

## Structure
```
config/
├── main.go
└── config/
    └── config.go
```

## config.go
```go
type Config struct {
    Port     int
    DBUrl    string
    LogLevel string
}

func Load() (*Config, error) { ... }
```

## Steps
1. Define `Config` struct
2. Read from `os.Getenv`
3. Parse `PORT` as int (handle `strconv.Atoi` error)
4. Return error if `DB_URL` is empty
5. Default `LOG_LEVEL` to `"info"`

## Test it
```bash
PORT=8080 DB_URL=postgres://localhost/mydb go run .
```
