package article

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

func testService(t *testing.T, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := client.New(srv.URL, "test-token", &client.Config{
		HTTPClient:   srv.Client(),
		APIVersion:   "2025-06",
		MaxRetries:   0,
		RetryWaitMin: 1 * time.Millisecond,
		RetryWaitMax: 5 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("client.New() error: %v", err)
	}
	return &Service{Client: c}
}

func TestList(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if q := r.URL.Query().Get("page_size"); q != "5" {
			t.Errorf("page_size = %q", q)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(ListResponse{
			Articles: []Article{
				{ID: "1", Title: "First"},
				{ID: "2", Title: "Second"},
			},
			Cursor: "next-cursor",
		})
	})

	resp, err := svc.List(context.Background(), &ListRequest{PageSize: 5})
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(resp.Articles) != 2 {
		t.Errorf("got %d articles, want 2", len(resp.Articles))
	}
	if resp.Articles[0].Title != "First" {
		t.Errorf("title = %q", resp.Articles[0].Title)
	}
	if resp.Cursor != "next-cursor" {
		t.Errorf("cursor = %q", resp.Cursor)
	}
}

func TestList_NilRequest(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(ListResponse{Articles: []Article{}})
	})

	resp, err := svc.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("List(nil) error: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		var body map[string]Article
		json.NewDecoder(r.Body).Decode(&body)
		a, ok := body["article"]
		if !ok {
			t.Fatal("missing 'article' key in body")
		}
		if a.Title != "Test" {
			t.Errorf("title = %q", a.Title)
		}
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]Article{
			"article": {ID: "new-123", Title: "Test"},
		})
	})

	a, err := svc.Create(context.Background(), &Article{Title: "Test"})
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if a.ID != "new-123" {
		t.Errorf("ID = %q", a.ID)
	}
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]Article{
			"article": {ID: "123", Title: "Found"},
		})
	})

	a, err := svc.Get(context.Background(), "123")
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if a.Title != "Found" {
		t.Errorf("title = %q", a.Title)
	}
}

func TestGet_NotFound(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte(`{"code":"not_found","message":"not found"}`))
	})

	_, err := svc.Get(context.Background(), "999")
	if err == nil {
		t.Fatal("expected error")
	}
	if !client.IsNotFound(err) {
		t.Errorf("expected 404, got: %v", err)
	}
}

func TestUpdate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]Article{
			"article": {ID: "123", Title: "Updated"},
		})
	})

	a, err := svc.Update(context.Background(), "123", &Article{Title: "Updated"})
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if a.Title != "Updated" {
		t.Errorf("title = %q", a.Title)
	}
}

func TestDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(200)
	})

	err := svc.Delete(context.Background(), "123")
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
}

func TestCount(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]int{"count": 42})
	})

	count, err := svc.Count(context.Background())
	if err != nil {
		t.Fatalf("Count() error: %v", err)
	}
	if count != 42 {
		t.Errorf("count = %d, want 42", count)
	}
}

func TestListAuthors(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string][]Author{
			"authors": {{Name: "Alice"}, {Name: "Bob"}},
		})
	})

	authors, err := svc.ListAuthors(context.Background())
	if err != nil {
		t.Fatalf("ListAuthors() error: %v", err)
	}
	if len(authors) != 2 {
		t.Errorf("got %d authors, want 2", len(authors))
	}
}
