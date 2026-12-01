package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kanapuli/mcp-kafka/catalog"
	"go.uber.org/zap"
)

func newTestHandler(t *testing.T) *KafkaHandler {
	t.Helper()
	logger := zap.NewNop().Sugar()
	reg := catalog.New(filepath.Join(t.TempDir(), "clusters.json"), logger)
	pool := NewClientPool(reg, clientSettings{ConsumerGroupID: "g", RequestTimeout: time.Second, SearchTimeout: time.Second, WaitMaxTimeout: time.Second}, logger)
	t.Cleanup(pool.Close)
	return &KafkaHandler{Pool: pool, Registry: reg, Logger: logger}
}

func TestClusterToolsLifecycle(t *testing.T) {
	h := newTestHandler(t)
	ctx := context.Background()

	if _, err := h.AddCluster(ctx, AddClusterRequest{Name: "dev", BootstrapServers: "PLAINTEXT://localhost:9092", SchemaRegistryURL: "http://localhost:8081/apis/ccompat/v7"}); err != nil {
		t.Fatal(err)
	}
	list, err := h.ListClusters(ctx, ListClustersRequest{})
	if err != nil {
		t.Fatal(err)
	}
	out := list.Content[0].TextContent.Text
	for _, n := range []string{"test", "qa", "prod-aks", "prod-cce", "dev"} {
		if !strings.Contains(out, `"`+n+`"`) {
			t.Errorf("falta %s en list_clusters", n)
		}
	}

	old, _ := h.Pool.Get(ctx, "dev")
	if _, err := h.UpdateCluster(ctx, UpdateClusterRequest{Name: "dev", BootstrapServers: "PLAINTEXT://localhost:9093"}); err != nil {
		t.Fatal(err)
	}
	if cur, _ := h.Pool.Get(ctx, "dev"); cur == old {
		t.Error("update debe invalidar el cliente cacheado")
	}
	if _, err := h.RemoveCluster(ctx, RemoveClusterRequest{Name: "dev"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Pool.Get(ctx, "dev"); err == nil {
		t.Error("dev debería no existir tras remove")
	}
}
