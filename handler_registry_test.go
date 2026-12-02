package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kanapuli/mcp-kafka/catalog"
	mcp_golang "github.com/metoro-io/mcp-golang"
	"go.uber.org/zap"
)

const testOrderSchema = `{"type":"record","name":"Order","fields":[{"name":"id","type":"string"}]}`

type stubRegistry struct {
	mu   sync.Mutex
	reqs []string
}

func (s *stubRegistry) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.reqs = append(s.reqs, r.Method+" "+r.URL.Path)
	s.mu.Unlock()
	switch r.URL.Path {
	case "/subjects":
		w.Write([]byte(`["orders-value","orders-key","payments-value"]`))
	case "/subjects/orders-value/versions/latest":
		w.Write([]byte(`{"subject":"orders-value","version":2,"id":6,"schema":"{\"type\":\"string\"}"}`))
	case "/subjects/orders-key/versions/latest":
		w.Write([]byte(`{"subject":"orders-key","version":1,"id":3,"schema":"{\"type\":\"string\"}"}`))
	case "/compatibility/subjects/orders-value/versions/latest":
		w.Write([]byte(`{"is_compatible":false,"messages":["campo total sin default"]}`))
	case "/compatibility/subjects/fantasma-value/versions/latest":
		w.Write([]byte(`{"is_compatible":true}`))
	case "/config":
		w.Write([]byte(`{"compatibilityLevel":"BACKWARD"}`))
	case "/config/orders-value":
		w.Write([]byte(`{"compatibilityLevel":"FULL"}`))
	default:
		w.WriteHeader(404)
		w.Write([]byte(`{"error_code":40401,"message":"not found"}`))
	}
}

func newRegistryHandler(t *testing.T) (*KafkaHandler, *stubRegistry) {
	t.Helper()
	stub := &stubRegistry{}
	srv := httptest.NewServer(stub)
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "clusters.json")
	content := `{"clusters":[{"name":"reg-local","bootstrap_servers":"localhost:9092","schema_registry_url":"` + srv.URL + `"},{"name":"sin-reg","bootstrap_servers":"localhost:9092","schema_registry_url":""}]}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	logger := zap.NewNop().Sugar()
	reg := catalog.New(path, logger)
	pool := NewClientPool(reg, clientSettings{RequestTimeout: time.Second}, logger)
	t.Cleanup(pool.Close)
	return &KafkaHandler{Pool: pool, Registry: reg, Logger: logger}, stub
}

func responseText(t *testing.T, r *mcp_golang.ToolResponse, err error) string {
	t.Helper()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	return r.Content[0].TextContent.Text
}

func TestRegistryToolsRequireValidCluster(t *testing.T) {
	h, stub := newRegistryHandler(t)
	ctx := context.Background()
	_, err := h.ListSubjects(ctx, ListSubjectsRequest{})
	if err == nil || !strings.Contains(err.Error(), "cluster es obligatorio; clusters disponibles:") {
		t.Fatalf("cluster ausente: %v", err)
	}
	_, err = h.GetSchemaByID(ctx, GetSchemaByIDRequest{Cluster: "x", SchemaID: 1})
	if err == nil || !strings.Contains(err.Error(), `cluster "x" no existe; clusters disponibles:`) {
		t.Fatalf("cluster inexistente: %v", err)
	}
	_, err = h.ListSubjects(ctx, ListSubjectsRequest{Cluster: "sin-reg"})
	if err == nil || !strings.Contains(err.Error(), `"sin-reg" no tiene registry configurado`) {
		t.Fatalf("sin registry: %v", err)
	}
	if len(stub.reqs) != 0 {
		t.Fatalf("no debía haber consultas: %v", stub.reqs)
	}
}

func TestListSubjectsFilterAndEmpty(t *testing.T) {
	h, _ := newRegistryHandler(t)
	ctx := context.Background()
	r, err := h.ListSubjects(ctx, ListSubjectsRequest{Cluster: "reg-local"})
	if out := responseText(t, r, err); !strings.Contains(out, "Subjects: 3") {
		t.Fatalf("listado: %s", out)
	}
	r, err = h.ListSubjects(ctx, ListSubjectsRequest{Cluster: "reg-local", Topic: "orders"})
	out := responseText(t, r, err)
	if !strings.Contains(out, "orders-value") || !strings.Contains(out, "orders-key") || strings.Contains(out, "payments-value") || !strings.Contains(out, "coincidencia parcial") {
		t.Fatalf("filtro: %s", out)
	}
	r, err = h.ListSubjects(ctx, ListSubjectsRequest{Cluster: "reg-local", Topic: "zzz-inexistente"})
	if out := responseText(t, r, err); !strings.Contains(out, `"reg-local" no tiene subjects`) {
		t.Fatalf("vacío: %s", out)
	}
}

func TestGetSchemaVariants(t *testing.T) {
	h, stub := newRegistryHandler(t)
	ctx := context.Background()
	r, err := h.GetSchema(ctx, GetSchemaRequest{Cluster: "reg-local", Topic: "orders"})
	if out := responseText(t, r, err); !strings.Contains(out, "Versión: 2") || !strings.Contains(out, "schema_id: 6") {
		t.Fatalf("por topic: %s", out)
	}
	r, err = h.GetSchema(ctx, GetSchemaRequest{Cluster: "reg-local", Topic: "orders", IncludeKey: true})
	if out := responseText(t, r, err); !strings.Contains(out, "orders-value") || !strings.Contains(out, "orders-key") {
		t.Fatalf("clave y valor: %s", out)
	}
	_, err = h.GetSchema(ctx, GetSchemaRequest{Cluster: "reg-local", Topic: "sin-esquema"})
	if err == nil || !strings.Contains(err.Error(), "sin-esquema-value") || !strings.Contains(err.Error(), "list_subjects") || !strings.Contains(err.Error(), "reg-local") {
		t.Fatalf("topic sin subject: %v", err)
	}
	n := len(stub.reqs)
	for _, req := range []GetSchemaRequest{
		{Cluster: "reg-local"},
		{Cluster: "reg-local", Topic: "orders", Subject: "orders-value"},
		{Cluster: "reg-local", Subject: "orders-value", Version: "0"},
		{Cluster: "reg-local", Subject: "orders-value", Version: "abc"},
	} {
		if _, err := h.GetSchema(ctx, req); err == nil {
			t.Errorf("%+v debía fallar", req)
		}
	}
	if len(stub.reqs) != n {
		t.Fatalf("la validación no debe consultar el registry: %v", stub.reqs[n:])
	}
}

func TestCompatibilityToolsAndReadOnly(t *testing.T) {
	h, stub := newRegistryHandler(t)
	ctx := context.Background()
	r, err := h.CheckSchemaCompatibility(ctx, CheckSchemaCompatibilityRequest{Cluster: "reg-local", Subject: "orders-value", Schema: testOrderSchema})
	out := responseText(t, r, err)
	if !strings.Contains(out, "NO COMPATIBLE") || !strings.Contains(out, "campo total sin default") || !strings.Contains(out, "no fue registrado") {
		t.Fatalf("incompatible: %s", out)
	}
	_, err = h.CheckSchemaCompatibility(ctx, CheckSchemaCompatibilityRequest{Cluster: "reg-local", Subject: "fantasma-value", Schema: testOrderSchema})
	if err == nil || !strings.Contains(err.Error(), "fantasma-value") || !strings.Contains(err.Error(), "reg-local") {
		t.Fatalf("subject inexistente debía fallar aunque el registry diga compatible: %v", err)
	}
	r, err = h.GetCompatibilityConfig(ctx, GetCompatibilityConfigRequest{Cluster: "reg-local"})
	if out := responseText(t, r, err); !strings.Contains(out, "Nivel global: BACKWARD") {
		t.Fatalf("global: %s", out)
	}
	r, err = h.GetCompatibilityConfig(ctx, GetCompatibilityConfigRequest{Cluster: "reg-local", Subject: "orders-value"})
	if out := responseText(t, r, err); !strings.Contains(out, "nivel propio FULL") {
		t.Fatalf("subject propio: %s", out)
	}
	r, err = h.GetCompatibilityConfig(ctx, GetCompatibilityConfigRequest{Cluster: "reg-local", Subject: "payments-value"})
	if out := responseText(t, r, err); !strings.Contains(out, "sin nivel propio; aplica el global BACKWARD") {
		t.Fatalf("subject sin nivel: %s", out)
	}
	for _, m := range stub.reqs {
		if strings.HasPrefix(m, "PUT") || strings.HasPrefix(m, "DELETE") || (strings.HasPrefix(m, "POST") && !strings.Contains(m, "/compatibility/")) {
			t.Errorf("método de escritura: %s", m)
		}
	}
}
