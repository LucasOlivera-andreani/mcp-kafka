package kafka

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hamba/avro/v2"
)

const testSchema = `{"type":"record","name":"Order","namespace":"test","fields":[{"name":"id","type":"string"},{"name":"amount","type":"double"}]}`

func confluentValue(t *testing.T, id int32, rec map[string]any) []byte {
	t.Helper()
	body, err := avro.Marshal(avro.MustParse(testSchema), rec)
	if err != nil {
		t.Fatal(err)
	}
	v := make([]byte, 5)
	binary.BigEndian.PutUint32(v[1:], uint32(id))
	return append(v, body...)
}

func fakeRegistry(t *testing.T, hits *int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			atomic.AddInt32(hits, 1)
		}
		if r.URL.Path != "/schemas/ids/7" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"schema": testSchema})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDecodeAvroOK(t *testing.T) { // ES_SPEC3_001
	srv := fakeRegistry(t, nil)
	d := &Decoder{Resolver: NewHTTPSchemaResolver(srv.URL)}
	got := d.Decode(context.Background(), confluentValue(t, 7, map[string]any{"id": "a-1", "amount": 12.5}))
	if got.Format != FormatAvro || got.SchemaID != 7 || got.DecodeError != "" {
		t.Fatalf("resultado inesperado: %+v", got)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(got.Text), &m); err != nil || m["id"] != "a-1" || m["amount"] != 12.5 {
		t.Fatalf("JSON inesperado %q: %v", got.Text, err)
	}
}

func TestDecodeRegistryDown(t *testing.T) { // ES_SPEC3_002
	srv := fakeRegistry(t, nil)
	url := srv.URL
	srv.Close()
	d := &Decoder{Resolver: NewHTTPSchemaResolver(url)}
	got := d.Decode(context.Background(), confluentValue(t, 7, map[string]any{"id": "x", "amount": 1.0}))
	if got.DecodeError == "" || !strings.Contains(got.DecodeError, "inaccesible") || got.Text != "" {
		t.Fatalf("se esperaba error de decodificación: %+v", got)
	}
}

func TestDecodeUnknownSchemaID(t *testing.T) { // ES_SPEC3_003
	srv := fakeRegistry(t, nil)
	d := &Decoder{Resolver: NewHTTPSchemaResolver(srv.URL)}
	got := d.Decode(context.Background(), confluentValue(t, 999, map[string]any{"id": "x", "amount": 1.0}))
	if !strings.Contains(got.DecodeError, "999") || got.SchemaID != 999 {
		t.Fatalf("el error debe incluir el id: %+v", got)
	}
}

func TestDecodeRegistryNotConfigured(t *testing.T) { // ES_SPEC3_004
	d := &Decoder{}
	got := d.Decode(context.Background(), confluentValue(t, 7, map[string]any{"id": "x", "amount": 1.0}))
	if got.Format != FormatText || got.Warning == "" || got.DecodeError != "" {
		t.Fatalf("se esperaba texto con advertencia: %+v", got)
	}
}

func TestDecodeNoMagicByteAndTombstone(t *testing.T) { // ES_SPEC3_005
	d := &Decoder{Resolver: NewHTTPSchemaResolver("http://127.0.0.1:1")}
	if got := d.Decode(context.Background(), []byte(`{"a":1}`)); got.Format != FormatText || got.Text != `{"a":1}` {
		t.Fatalf("texto: %+v", got)
	}
	if got := d.Decode(context.Background(), nil); got.Format != FormatNull {
		t.Fatalf("tombstone: %+v", got)
	}
}

func TestResolverSingleFetchUnderConcurrency(t *testing.T) {
	var hits int32
	srv := fakeRegistry(t, &hits)
	r := NewHTTPSchemaResolver(srv.URL)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.Resolve(context.Background(), 7); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if hits != 1 {
		t.Fatalf("se esperaba 1 consulta al registry, hubo %d", hits)
	}
}

func TestResolverRejectsOversizeResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("a"), maxSchemaResponseBytes+10))
	}))
	defer srv.Close()
	_, err := NewHTTPSchemaResolver(srv.URL).Resolve(context.Background(), 1)
	if err == nil || !strings.Contains(err.Error(), "tamaño máximo") {
		t.Fatalf("se esperaba error por tamaño, got %v", err)
	}
}

func TestIntegrationApicurio(t *testing.T) {
	base := "http://localhost:8081/apis/ccompat/v7"
	resp, err := http.Get(base + "/subjects")
	if err != nil || resp.StatusCode != 200 {
		t.Skip("Apicurio no disponible")
	}
	resp.Body.Close()

	payload, _ := json.Marshal(map[string]string{"schema": testSchema})
	subject := fmt.Sprintf("it-%d-value", time.Now().UnixNano())
	pr, err := http.Post(base+"/subjects/"+subject+"/versions", "application/vnd.schemaregistry.v1+json", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Body.Close()
	var out struct {
		ID int32 `json:"id"`
	}
	if err := json.NewDecoder(pr.Body).Decode(&out); err != nil || out.ID == 0 {
		t.Fatalf("no se pudo registrar el schema: %v", err)
	}

	d := &Decoder{Resolver: NewHTTPSchemaResolver(base)}
	got := d.Decode(context.Background(), confluentValue(t, out.ID, map[string]any{"id": "z", "amount": 3.0}))
	if got.Format != FormatAvro || got.DecodeError != "" || !strings.Contains(got.Text, `"id":"z"`) {
		t.Fatalf("decodificación contra Apicurio: %+v", got)
	}
	if got := d.Decode(context.Background(), confluentValue(t, 987654, map[string]any{"id": "q", "amount": 1.0})); got.DecodeError == "" {
		t.Fatal("el id desconocido debe informar error")
	}
}
