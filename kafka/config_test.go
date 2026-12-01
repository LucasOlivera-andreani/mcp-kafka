package kafka

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseBrokers(t *testing.T) {
	cases := []struct {
		name    string
		in      []string
		tls     bool
		wantErr bool
	}{
		{"ssl", []string{"ssl://a:9093", "ssl://b:9093"}, true, false},
		{"ssl mayúsculas", []string{"SSL://a:443"}, true, false},
		{"plaintext", []string{"plaintext://a:9092"}, false, false},
		{"sin esquema", []string{"a:9092"}, false, false},
		{"mezcla", []string{"ssl://a:9093", "b:9092"}, false, true},
		{"esquema desconocido", []string{"http://a:1"}, false, true},
		{"vacio", nil, false, true},
		{"sin host", []string{"ssl://"}, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			addrs, useTLS, err := ParseBrokers(c.in)
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
			if err == nil && (useTLS != c.tls || strings.Contains(addrs[0], "://")) {
				t.Fatalf("tls=%v addrs=%v", useTLS, addrs)
			}
		})
	}
}

func TestBuildTLSConfigInvalidCA(t *testing.T) {
	if _, err := buildTLSConfig("no-existe.pem"); err == nil {
		t.Fatal("se esperaba error por CA inexistente")
	}
	f := t.TempDir() + "/x.pem"
	_ = os.WriteFile(f, []byte("basura"), 0o600)
	if _, err := buildTLSConfig(f); err == nil {
		t.Fatal("se esperaba error por PEM inválido")
	}
}

func newTLSClient(t *testing.T, ca string) *Client {
	t.Helper()
	opts := []kafkaOptions{
		WithBootstrapServers([]string{"ssl://localhost:9093"}),
		WithRequestTimeout(5 * time.Second),
	}
	if ca != "" {
		opts = append(opts, WithTLSCAFile(ca))
	}
	c, err := NewClient(opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func requireBroker(t *testing.T, addr string) {
	t.Helper()
	c, err := NewClient(WithBootstrapServers([]string{addr}), WithRequestTimeout(3*time.Second))
	if err != nil {
		t.Skip(err)
	}
	defer c.Close()
	if err := c.Ping(context.Background()); err != nil {
		t.Skipf("broker %s no disponible", addr)
	}
}

func TestIntegrationTLSTrustedAndUntrusted(t *testing.T) {
	requireBroker(t, "localhost:9092")
	ctx := context.Background()

	if err := newTLSClient(t, "../certs/test-ca.pem").Ping(ctx); err != nil {
		t.Fatalf("TLS con CA correcta debe conectar: %v", err)
	}
	err := newTLSClient(t, "../certs/otro-ca.pem").Ping(ctx)
	if err == nil || !strings.Contains(err.Error(), "no es confiable") {
		t.Fatalf("se esperaba error de certificado no confiable, got %v", err)
	}
}

func TestIntegrationListAndDescribe(t *testing.T) {
	requireBroker(t, "localhost:9092")
	c, err := NewClient(WithBootstrapServers([]string{"localhost:9092"}), WithRequestTimeout(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := context.Background()
	if _, err := c.ListTopics(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DescribeTopic(ctx, "topic-que-no-existe-xyz"); err == nil || !strings.Contains(err.Error(), "no existe") {
		t.Fatalf("se esperaba 'no existe', got %v", err)
	}
}
