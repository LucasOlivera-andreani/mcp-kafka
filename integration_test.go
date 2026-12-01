package main

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kanapuli/mcp-kafka/catalog"
)

// Integración contra el docker-compose local (9092 plaintext, 9093 TLS); se omite si no está levantado.
func TestClusterEntriesAgainstLocalBroker(t *testing.T) {
	for _, addr := range []string{"localhost:9092", "localhost:9093"} {
		c, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			t.Skipf("broker local no disponible: %v", err)
		}
		c.Close()
	}
	ca, err := filepath.Abs(filepath.Join("certs", "test-ca.pem"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ca); err != nil {
		t.Skip("falta certs/test-ca.pem")
	}
	h := newTestHandler(t)
	reg := "http://localhost:8081/apis/ccompat/v7"
	for _, c := range []catalog.Cluster{
		{Name: "l-plain", BootstrapServers: "PLAINTEXT://localhost:9092", SchemaRegistryURL: reg},
		{Name: "l-tls", BootstrapServers: "SSL://localhost:9093", SchemaRegistryURL: reg, TLSCAFile: ca},
		{Name: "l-untrusted", BootstrapServers: "SSL://localhost:9093", SchemaRegistryURL: reg},
	} {
		if err := h.Registry.Add(c); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, name := range []string{"l-plain", "l-tls"} {
		if _, err := h.ListTopics(ctx, Request{Cluster: name}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := h.ListTopics(ctx, Request{Cluster: "l-untrusted"}); err == nil {
		t.Error("l-untrusted debería fallar por certificado no confiable")
	} else if !strings.Contains(strings.ToLower(err.Error()), "certificate") && !strings.Contains(strings.ToLower(err.Error()), "x509") {
		t.Logf("error (no TLS explícito): %v", err)
	}
}
