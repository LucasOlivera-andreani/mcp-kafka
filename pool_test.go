package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kanapuli/mcp-kafka/catalog"
	"go.uber.org/zap"
)

func newTestPool(t *testing.T) *ClientPool {
	t.Helper()
	logger := zap.NewNop().Sugar()
	reg := catalog.New(filepath.Join(t.TempDir(), "clusters.json"), logger)
	p := NewClientPool(reg, clientSettings{ConsumerGroupID: "g", RequestTimeout: time.Second, SearchTimeout: time.Second, WaitMaxTimeout: time.Second}, logger)
	t.Cleanup(p.Close)
	return p
}

func TestPoolRequiresCluster(t *testing.T) {
	p := newTestPool(t)
	_, err := p.Get(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "cluster es obligatorio; clusters disponibles:") {
		t.Fatalf("error inesperado: %v", err)
	}
	_, err = p.Get(context.Background(), "nope")
	if err == nil || !strings.Contains(err.Error(), `cluster "nope" no existe; clusters disponibles:`) {
		t.Fatalf("error inesperado: %v", err)
	}
}

func TestPoolReuseInvalidateConcurrent(t *testing.T) {
	p := newTestPool(t)
	ctx := context.Background()
	a, err := p.Get(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := p.Get(ctx, "test")
	if a != b {
		t.Fatal("se esperaba reutilizar el cliente")
	}
	p.Invalidate("test")
	c, err := p.Get(ctx, "test")
	if err != nil || c == a {
		t.Fatalf("se esperaba un cliente nuevo tras Invalidate: %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := p.Get(ctx, "test"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}

func TestPoolRegistry(t *testing.T) {
	p := newTestPool(t)
	if _, err := p.Registry(""); err == nil || !strings.Contains(err.Error(), "cluster es obligatorio") {
		t.Fatalf("cluster ausente: %v", err)
	}
	if _, err := p.Registry("nope"); err == nil || !strings.Contains(err.Error(), `cluster "nope" no existe`) {
		t.Fatalf("cluster inexistente: %v", err)
	}
	a, err := p.Registry("test")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := p.Registry("test"); a != b {
		t.Fatal("se esperaba reutilizar el cliente de registry")
	}
	p.Invalidate("test")
	if c, _ := p.Registry("test"); c == a {
		t.Fatal("se esperaba un cliente nuevo tras Invalidate")
	}
}

func TestPoolRegistryWithoutURL(t *testing.T) {
	logger := zap.NewNop().Sugar()
	path := filepath.Join(t.TempDir(), "clusters.json")
	if err := os.WriteFile(path, []byte(`{"clusters":[{"name":"sin-reg","bootstrap_servers":"localhost:9092","schema_registry_url":""}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p := NewClientPool(catalog.New(path, logger), clientSettings{RequestTimeout: time.Second}, logger)
	t.Cleanup(p.Close)
	if _, err := p.Registry("sin-reg"); err == nil || !strings.Contains(err.Error(), `"sin-reg" no tiene registry configurado`) {
		t.Fatalf("sin registry: %v", err)
	}
}