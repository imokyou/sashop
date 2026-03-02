package product

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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
		if q := r.URL.Query().Get("page_size"); q != "10" {
			t.Errorf("page_size = %q", q)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(ListResponse{
			Products: []Product{
				{ID: "prod-1", Title: "Widget"},
				{ID: "prod-2", Title: "Gadget"},
			},
		})
	})

	resp, err := svc.List(context.Background(), &ListRequest{PageSize: 10})
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(resp.Products) != 2 {
		t.Errorf("got %d products", len(resp.Products))
	}
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/prod-1") {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]Product{
			"product": {ID: "prod-1", Title: "Widget", BodyHTML: "<p>Nice</p>"},
		})
	})

	p, err := svc.Get(context.Background(), "prod-1")
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if p.Title != "Widget" {
		t.Errorf("title = %q", p.Title)
	}
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]Product{
			"product": {ID: "new-prod", Title: "New Widget"},
		})
	})

	p, err := svc.Create(context.Background(), &Product{Title: "New Widget"})
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if p.ID != "new-prod" {
		t.Errorf("ID = %q", p.ID)
	}
}

func TestUpdate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]Product{
			"product": {ID: "prod-1", Title: "Updated Widget"},
		})
	})

	p, err := svc.Update(context.Background(), "prod-1", &Product{Title: "Updated Widget"})
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if p.Title != "Updated Widget" {
		t.Errorf("title = %q", p.Title)
	}
}

func TestDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(200)
	})

	err := svc.Delete(context.Background(), "prod-1")
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
}

func TestCount(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]int{"count": 100})
	})

	count, err := svc.Count(context.Background())
	if err != nil {
		t.Fatalf("Count() error: %v", err)
	}
	if count != 100 {
		t.Errorf("count = %d", count)
	}
}

func TestListVariants(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "variants") {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(struct {
			Variants []Variant `json:"variants"`
		}{
			Variants: []Variant{
				{ID: "var-1", Title: "Small", Price: "9.99"},
				{ID: "var-2", Title: "Large", Price: "19.99"},
			},
		})
	})

	variants, err := svc.ListVariants(context.Background(), "prod-1", "", 0)
	if err != nil {
		t.Fatalf("ListVariants() error: %v", err)
	}
	if len(variants) != 2 {
		t.Errorf("got %d variants", len(variants))
	}
	if variants[1].Price != "19.99" {
		t.Errorf("price = %q", variants[1].Price)
	}
}

func TestListImages(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "images") {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(struct {
			Images []Image `json:"images"`
		}{
			Images: []Image{{ID: "img-1", Src: "https://example.com/img.jpg"}},
		})
	})

	images, err := svc.ListImages(context.Background(), "prod-1")
	if err != nil {
		t.Fatalf("ListImages() error: %v", err)
	}
	if len(images) != 1 {
		t.Errorf("got %d images", len(images))
	}
}

func TestListCollections(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(struct {
			Collections []Collection `json:"collections"`
		}{
			Collections: []Collection{
				{ID: "col-1", Title: "Summer"},
			},
		})
	})

	cols, err := svc.ListCollections(context.Background(), "", 0)
	if err != nil {
		t.Fatalf("ListCollections() error: %v", err)
	}
	if len(cols) != 1 || cols[0].Title != "Summer" {
		t.Errorf("collections = %+v", cols)
	}
}

func TestGet_NotFound(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte(`{"code":"not_found","message":"product not found"}`))
	})

	_, err := svc.Get(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}
	if !client.IsNotFound(err) {
		t.Errorf("expected 404, got: %v", err)
	}
}

func TestGet_RateLimited(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte(`{"code":"rate_limited"}`))
	})

	_, err := svc.Get(context.Background(), "prod-1")
	if err == nil {
		t.Fatal("expected error")
	}
	if !client.IsRateLimited(err) {
		t.Errorf("expected rate limited, got: %v", err)
	}
}
