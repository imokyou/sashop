package filecenter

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
		HTTPClient: srv.Client(), APIVersion: "2025-06", MaxRetries: 0,
		RetryWaitMin: 1 * time.Millisecond, RetryWaitMax: 5 * time.Millisecond,
	})
	if err != nil { t.Fatalf("client.New() error: %v", err) }
	return &Service{Client: c}
}

func TestList(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]File{"files": {{ID: "f1", FileName: "logo.png"}}})
})
	files, err := svc.List(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(files) != 1 { t.Errorf("got %d", len(files)) }
}

func TestCreateUpload(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]UploadTask{"task": {ID: "task1", UploadURL: "https://cdn.example.com/upload"}})
})
	task, err := svc.CreateUpload(context.Background(), "img.jpg", 1024, "image/jpeg")
	if err != nil { t.Fatalf("error: %v", err) }
	if task.UploadURL == "" { t.Error("UploadURL empty") }
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]File{"file": {ID: "f1", FileName: "logo.png"}})
})
	f, err := svc.Get(context.Background(), "f1")
	if err != nil { t.Fatalf("error: %v", err) }
	if f.FileName != "logo.png" { t.Errorf("name = %q", f.FileName) }
}

func TestDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.Delete(context.Background(), "f1"); err != nil { t.Fatalf("error: %v", err) }
}
