# Mini Project: Interview Practice CLI

## Goal
A CLI tool that quizzes you on Go concepts and coding problems.

## Features
- Random question from question bank
- Multiple modes: `--topic=concurrency`, `--topic=basics`
- Timer per question
- Score tracking

## Structure
```
quiz/
├── main.go
├── questions/
│   ├── basics.json
│   ├── concurrency.json
│   └── coding.json
└── quiz/
    └── engine.go
```

## Usage
```bash
go run . --topic=concurrency --count=5
go run . --random
```

## Steps
1. Load questions from JSON
2. Display question with timer
3. Accept text input (for explanation) or multiple choice
4. Score: correct/total
5. Show explanation after each answer
