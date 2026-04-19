package main

// Solutions are embedded in examples.go (URL Shortener) and mini_project.md.
// Below are solutions to the exercises.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Exercise 2: Todo persistence
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type TodoStore struct {
	path  string
	tasks []Task
}

func NewTodoStore(path string) (*TodoStore, error) {
	s := &TodoStore{path: path}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) { return s, nil }
	if err != nil { return nil, err }
	return s, json.Unmarshal(data, &s.tasks)
}

func (s *TodoStore) Save() error {
	data, err := json.MarshalIndent(s.tasks, "", "  ")
	if err != nil { return err }
	tmp := s.path + ".tmp"
	if err = os.WriteFile(tmp, data, 0644); err != nil { return err }
	return os.Rename(tmp, s.path) // atomic write
}

func (s *TodoStore) Add(title string) Task {
	id := 1
	if len(s.tasks) > 0 { id = s.tasks[len(s.tasks)-1].ID + 1 }
	t := Task{ID: id, Title: title, CreatedAt: time.Now()}
	s.tasks = append(s.tasks, t)
	return t
}

// Exercise 8: File upload metadata
type FileMetadata struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "file too large", 413)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file", 400)
		return
	}
	defer file.Close()

	meta := FileMetadata{
		ID:          fmt.Sprintf("file_%d", time.Now().UnixNano()),
		Name:        header.Filename,
		Size:        header.Size,
		ContentType: header.Header.Get("Content-Type"),
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(meta)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /upload", uploadHandler)
	fmt.Println("File service on :8082")
	http.ListenAndServe(":8082", mux)
}
