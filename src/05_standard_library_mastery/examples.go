package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price,omitempty"`
}

func main() {
	jsonDemo()
	fileDemo()
	timeDemo()
	httpDemo()
	contextDemo()
}

func jsonDemo() {
	fmt.Println("=== JSON ===")
	p := Product{ID: 1, Name: "Widget", Price: 9.99}

	// Marshal
	data, _ := json.Marshal(p)
	fmt.Println(string(data))

	// Unmarshal
	var p2 Product
	json.Unmarshal([]byte(`{"id":2,"name":"Gadget"}`), &p2)
	fmt.Printf("Unmarshalled: %+v\n", p2)

	// Stream
	var sb strings.Builder
	json.NewEncoder(&sb).Encode(p)
	fmt.Print("Streamed:", sb.String())
}

func fileDemo() {
	fmt.Println("=== Files ===")
	path := "/tmp/go_stdlib_test.txt"
	os.WriteFile(path, []byte("Hello, Go!"), 0644)

	data, _ := os.ReadFile(path)
	fmt.Println("Read:", string(data))
	os.Remove(path)
}

func timeDemo() {
	fmt.Println("=== Time ===")
	now := time.Now()
	fmt.Println("Now:", now.Format(time.RFC3339))
	fmt.Println("UTC:", now.UTC().Format("2006-01-02"))

	t1 := time.Now()
	time.Sleep(10 * time.Millisecond)
	elapsed := time.Since(t1)
	fmt.Printf("Elapsed: %v\n", elapsed)
}

func httpDemo() {
	fmt.Println("=== HTTP ===")

	// Test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		products := []Product{{1, "Widget", 9.99}, {2, "Gadget", 19.99}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)
	}))
	defer ts.Close()

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(ts.URL)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Response:", string(body))
}

func contextDemo() {
	fmt.Println("=== Context ===")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// Simulate slow operation
	done := make(chan struct{})
	go func() {
		time.Sleep(200 * time.Millisecond)
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("Completed")
	case <-ctx.Done():
		fmt.Println("Context expired:", ctx.Err())
	}
}
