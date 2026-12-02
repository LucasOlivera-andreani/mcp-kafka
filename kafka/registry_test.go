package kafka

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const orderSchema = `{"type":"record","name":"Order","fields":[{"name":"id","type":"string"}]}`

func jsonString(s string) (string, error) { b, err := json.Marshal(s); return string(b), err }
func itoa(n int) string                    { return strconv.Itoa(n) }

type stubRegistry struct {
	mu      sync.Mutex
	methods []string
	hits    atomic.Int32
}

func (f *stubRegistry) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		f.mu.Lock()
		f.methods = append(f.methods, r.Method+" "+r.URL.Path)
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/subjects":
			w.Write([]byte(`["orders-value","orders-key","payments-value"]`))
		case r.URL.Path == "/subjects/orders-value/versions":
			w.Write([]byte(`[1,2]`))
		case r.URL.Path == "/subjects/orders-value/versions/1", r.URL.Path == "/subjects/orders-value/versions/latest", r.URL.Path == "/subjects/orders-value/versions/2":
			v := 2
			if strings.HasSuffix(r.URL.Path, "/1") {
				v = 1
			}
			js, _ := jsonString(orderSchema)
			w.Write([]byte(`{"subject":"orders-value","version":` + itoa(v) + `,"id":` + itoa(v+4) + `,"schema":` + js + `}`))
		case r.URL.Path == "/subjects/proto-value/versions/latest":
			w.Write([]byte(`{"subject":"proto-value","version":1,"id":9,"schema":"x","schemaType":"PROTOBUF"}`))
		case r.URL.Path == "/subjects/nope-value/versions/latest", r.URL.Path == "/subjects/nope-value/versions":
			w.WriteHeader(404)
			w.Write([]byte(`{"error_code":40401,"message":"Subject not found"}`))
		case strings.HasPrefix(r.URL.Path, "/subjects/orders-value/versions/"):
			w.WriteHeader(404)
			w.Write([]byte(`{"error_code":40402,"message":"Version not found"}`))
		case r.URL.Path == "/schemas/ids/5":
			js, _ := jsonString(orderSchema)
			w.Write([]byte(`{"schema":` + js + `}`))
		case r.URL.Path == "/schemas/ids/500":
			w.WriteHeader(500)
			w.Write([]byte(`{"error_code":50001,"message":"fallo interno de prueba"}`))
		case r.URL.Path == "/schemas/ids/600":
			w.Write([]byte(`{"schema":"` + strings.Repeat("a", maxSchemaResponseBytes) + `"}`))
		case strings.HasPrefix(r.URL.Path, "/schemas/ids/"):
			w.WriteHeader(404)
			w.Write([]byte(`{"error_code":40403,"message":"Schema not found"}`))
		case strings.HasPrefix(r.URL.Path, "/compatibility/subjects/orders-value/versions/"):
			if strings.Contains(r.URL.Query().Get("verbose"), "true") && r.Method == http.MethodPost {
				body := make([]byte, 4096)
				n, _ := r.Body.Read(body)
				if strings.Contains(string(body[:n]), "total") {
					w.Write([]byte(`{"is_compatible":false,"messages":["Incompatible: campo total sin default"]}`))
					return
				}
				w.Write([]byte(`{"is_compatible":true}`))
				return
			}
			w.WriteHeader(405)
		case r.URL.Path == "/config":
			w.Write([]byte(`{"compatibilityLevel":"BACKWARD"}`))
		case r.URL.Path == "/config/orders-value":
			w.Write([]byte(`{"compatibilityLevel":"FULL"}`))
		case strings.HasPrefix(r.URL.Path, "/config/"):
			w.WriteHeader(404)
			w.Write([]byte(`{"error_code":40408,"message":"no config"}`))
		default:
			w.WriteHeader(404)
		}
	})
	return mux
}

func newFake(t *testing.T) (*RegistryClient, *stubRegistry) {
	t.Helper()
	f := &stubRegistry{}
	srv := httptest.NewServer(f.handler())
	t.Cleanup(srv.Close)
	return NewRegistryClient("reg-test", srv.URL), f
}

func TestRegistrySubjectsAndSchema(t *testing.T) {
	c, _ := newFake(t)
	ctx := context.Background()
	subs, err := c.Subjects(ctx)
	if err != nil || len(subs) != 3 {
		t.Fatalf("subjects: %v %v", subs, err)
	}
	info, err := c.Schema(ctx, "orders-value", "")
	if err != nil || info.Version != 2 || info.ID != 6 || info.Schema != orderSchema {
		t.Fatalf("schema latest: %+v %v", info, err)
	}
	info, err = c.Schema(ctx, "orders-value", "1")
	if err != nil || info.Version != 1 || info.ID != 5 {
		t.Fatalf("schema v1: %+v %v", info, err)
	}
	vs, err := c.Versions(ctx, "orders-value")
	if err != nil || len(vs) != 2 || vs[0].ID != 5 || vs[1].ID != 6 {
		t.Fatalf("versions: %+v %v", vs, err)
	}
}

func TestRegistryNotFoundErrorsNameCluster(t *testing.T) {
	c, _ := newFake(t)
	ctx := context.Background()
	if _, err := c.Schema(ctx, "nope-value", "latest"); err == nil || !strings.Contains(err.Error(), `"nope-value"`) || !strings.Contains(err.Error(), `"reg-test"`) {
		t.Fatalf("subject inexistente: %v", err)
	}
	if _, err := c.Schema(ctx, "orders-value", "99"); err == nil || !strings.Contains(err.Error(), "versión 99") {
		t.Fatalf("versión inexistente: %v", err)
	}
	if _, err := c.Versions(ctx, "nope-value"); err == nil || !strings.Contains(err.Error(), "reg-test") {
		t.Fatalf("versiones: %v", err)
	}
	if _, err := c.SchemaByID(ctx, 99999999); err == nil || !strings.Contains(err.Error(), "cluster equivocado") || !strings.Contains(err.Error(), "99999999") {
		t.Fatalf("id inexistente: %v", err)
	}
}

func TestRegistryValidationMakesNoRequests(t *testing.T) {
	c, f := newFake(t)
	ctx := context.Background()
	for _, v := range []string{"0", "-1", "abc"} {
		if _, err := c.Schema(ctx, "orders-value", v); err == nil {
			t.Errorf("version %q debía fallar", v)
		}
	}
	for _, id := range []int{0, -3} {
		if _, err := c.SchemaByID(ctx, id); err == nil {
			t.Errorf("id %d debía fallar", id)
		}
	}
	for _, cand := range []string{"{no es json", `{"type":"record","name":"X"}`} {
		if _, err := c.CheckCompatibility(ctx, "orders-value", "", cand); err == nil {
			t.Errorf("candidato %q debía fallar", cand)
		}
	}
	if f.hits.Load() != 0 {
		t.Fatalf("la validación no debe consultar el registry: %d peticiones", f.hits.Load())
	}
}

func TestRegistryCompatibility(t *testing.T) {
	c, f := newFake(t)
	ctx := context.Background()
	ok, err := c.CheckCompatibility(ctx, "orders-value", "", orderSchema)
	if err != nil || !ok.Compatible {
		t.Fatalf("compatible: %+v %v", ok, err)
	}
	bad, err := c.CheckCompatibility(ctx, "orders-value", "", `{"type":"record","name":"Order","fields":[{"name":"id","type":"string"},{"name":"total","type":"int"}]}`)
	if err != nil || bad.Compatible || len(bad.Messages) != 1 {
		t.Fatalf("incompatible: %+v %v", bad, err)
	}
	if _, err := c.CheckCompatibility(ctx, "nope-value", "", orderSchema); err == nil {
		t.Fatal("subject inexistente debía fallar")
	}
	for _, m := range f.methods {
		if strings.HasPrefix(m, "POST ") && !strings.Contains(m, "/compatibility/") {
			t.Errorf("POST inesperado: %s", m)
		}
		if strings.HasPrefix(m, "PUT ") || strings.HasPrefix(m, "DELETE ") {
			t.Errorf("método de escritura: %s", m)
		}
	}
}

func TestRegistryConfig(t *testing.T) {
	c, _ := newFake(t)
	ctx := context.Background()
	g, err := c.Config(ctx, "")
	if err != nil || g.Level != "BACKWARD" {
		t.Fatalf("global: %+v %v", g, err)
	}
	s, err := c.Config(ctx, "orders-value")
	if err != nil || s.Level != "FULL" || !s.Found {
		t.Fatalf("subject: %+v %v", s, err)
	}
	n, err := c.Config(ctx, "payments-value")
	if err != nil || n.Found {
		t.Fatalf("sin nivel propio: %+v %v", n, err)
	}
}

func TestRegistryErrorsAndLimits(t *testing.T) {
	c, _ := newFake(t)
	ctx := context.Background()
	if _, err := c.SchemaByID(ctx, 500); err == nil || !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "fallo interno de prueba") || !strings.Contains(err.Error(), "reg-test") {
		t.Fatalf("estado inesperado: %v", err)
	}
	if _, err := c.SchemaByID(ctx, 600); err == nil || !strings.Contains(err.Error(), "excede el tamaño máximo") {
		t.Fatalf("respuesta grande: %v", err)
	}
	if _, err := c.Schema(ctx, "proto-value", ""); err == nil || !strings.Contains(err.Error(), "solo se soportan esquemas Avro") {
		t.Fatalf("no Avro: %v", err)
	}
	down := NewRegistryClient("reg-caido", "http://127.0.0.1:1")
	if _, err := down.Subjects(ctx); err == nil || !strings.Contains(err.Error(), `"reg-caido"`) {
		t.Fatalf("registry caído: %v", err)
	}
}

func TestRegistryConcurrentCalls(t *testing.T) {
	c, _ := newFake(t)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			info, err := c.Schema(context.Background(), "orders-value", "")
			if err != nil || info.ID != 6 {
				t.Errorf("concurrente: %+v %v", info, err)
			}
		}()
	}
	wg.Wait()
}
