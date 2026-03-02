package webhook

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
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string][]Webhook{"webhooks": {{ID: "w1", Topic: "orders/create"}}})
	})
	whs, err := svc.List(context.Background(), "", 10)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(whs) != 1 {
		t.Errorf("got %d", len(whs))
	}
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]Webhook{"webhook": {ID: "w1", Topic: "orders/create"}})
	})
	wh, err := svc.Create(context.Background(), &Webhook{Topic: "orders/create", Address: "https://example.com"})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if wh.ID != "w1" {
		t.Errorf("ID = %q", wh.ID)
	}
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]Webhook{"webhook": {ID: "w1"}})
	})
	wh, err := svc.Get(context.Background(), "w1")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if wh.ID != "w1" {
		t.Errorf("ID = %q", wh.ID)
	}
}

func TestUpdate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]Webhook{"webhook": {ID: "w1", Address: "https://new.com"}})
	})
	wh, err := svc.Update(context.Background(), "w1", &Webhook{Address: "https://new.com"})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if wh.Address != "https://new.com" {
		t.Errorf("address = %q", wh.Address)
	}
}

func TestDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})
	if err := svc.Delete(context.Background(), "w1"); err != nil {
		t.Fatalf("error: %v", err)
	}
}

func TestCount(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]int{"count": 3})
	})
	c, err := svc.Count(context.Background())
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if c != 3 {
		t.Errorf("count = %d", c)
	}
}
