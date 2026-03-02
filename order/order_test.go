package order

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
		if !strings.Contains(r.URL.Path, "orders") {
			t.Errorf("path = %s, should contain 'orders'", r.URL.Path)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(ListResponse{
			Orders: []Order{
				{ID: "ord-1", OrderNumber: "1001", TotalPrice: "99.99"},
				{ID: "ord-2", OrderNumber: "1002", TotalPrice: "49.99"},
			},
		})
	})

	resp, err := svc.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(resp.Orders) != 2 {
		t.Errorf("got %d orders, want 2", len(resp.Orders))
	}
	if resp.Orders[0].TotalPrice != "99.99" {
		t.Errorf("total_price = %q", resp.Orders[0].TotalPrice)
	}
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/ord-123") {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]Order{
			"order": {ID: "ord-123", OrderNumber: "1001"},
		})
	})

	o, err := svc.Get(context.Background(), "ord-123")
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if o.OrderNumber != "1001" {
		t.Errorf("order_number = %q", o.OrderNumber)
	}
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]Order{
			"order": {ID: "new-ord", OrderNumber: "1003"},
		})
	})

	o, err := svc.Create(context.Background(), &Order{})
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if o.ID != "new-ord" {
		t.Errorf("ID = %q", o.ID)
	}
}

func TestCancel(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/cancel") {
			t.Errorf("path = %s, should contain /cancel", r.URL.Path)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]Order{
			"order": {ID: "ord-1", FinancialStatus: "voided"},
		})
	})

	o, err := svc.Cancel(context.Background(), "ord-1", "customer_request")
	if err != nil {
		t.Fatalf("Cancel() error: %v", err)
	}
	if o.FinancialStatus != "voided" {
		t.Errorf("financial_status = %q", o.FinancialStatus)
	}
}

func TestListTransactions(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "transactions") {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(struct {
			Transactions []Transaction `json:"transactions"`
		}{
			Transactions: []Transaction{{ID: "txn-1", Amount: "50.00"}},
		})
	})

	txns, err := svc.ListTransactions(context.Background(), "ord-1")
	if err != nil {
		t.Fatalf("ListTransactions() error: %v", err)
	}
	if len(txns) != 1 {
		t.Errorf("got %d transactions", len(txns))
	}
}

func TestListRisks(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "risks") {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(struct {
			Risks []Risk `json:"risks"`
		}{
			Risks: []Risk{{ID: "risk-1", Score: "0.9", Recommendation: "cancel"}},
		})
	})

	risks, err := svc.ListRisks(context.Background(), "ord-1")
	if err != nil {
		t.Fatalf("ListRisks() error: %v", err)
	}
	if len(risks) != 1 || risks[0].Score != "0.9" {
		t.Errorf("risks = %+v", risks)
	}
}

func TestGet_Error(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"code":"internal","message":"server error"}`))
	})

	_, err := svc.Get(context.Background(), "ord-1")
	if err == nil {
		t.Fatal("expected error")
	}
	if !client.IsServerError(err) {
		t.Errorf("expected server error, got: %v", err)
	}
}
