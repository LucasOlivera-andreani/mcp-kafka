package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newReg(t *testing.T) (*Registry, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "clusters.json")
	return New(p, nil), p
}

func valid(name string) Cluster {
	return Cluster{Name: name, BootstrapServers: "localhost:9092", SchemaRegistryURL: "http://localhost:8081/apis/ccompat/v7"}
}

func find(t *testing.T, r *Registry, name string) Cluster {
	t.Helper()
	cs, err := r.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cs {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no existe %s", name)
	return Cluster{}
}

func TestDefaultsWithoutFile(t *testing.T) { // ES_SPEC1_001 / 002
	r, _ := newReg(t)
	cs, err := r.List()
	if err != nil || len(cs) != 4 {
		t.Fatalf("esperaba 4 defaults, err=%v n=%d", err, len(cs))
	}
	for _, c := range cs {
		if c.Origin != OriginDefault {
			t.Errorf("%s origen %s", c.Name, c.Origin)
		}
		if (c.Name == "test") != c.Verified {
			t.Errorf("%s verified=%v", c.Name, c.Verified)
		}
	}
}

func TestResolveErrors(t *testing.T) { // ES_SPEC1_003 / 004
	r, _ := newReg(t)
	_, err := r.Resolve("")
	if err == nil || !strings.HasPrefix(err.Error(), "cluster es obligatorio; clusters disponibles: test, qa") {
		t.Errorf("error ausente: %v", err)
	}
	_, err = r.Resolve("x")
	if err == nil || !strings.HasPrefix(err.Error(), `cluster "x" no existe; clusters disponibles: `) {
		t.Errorf("error inexistente: %v", err)
	}
}

func TestAddAndPersist(t *testing.T) { // ES_SPEC1_009 / 010 / 011
	r, p := newReg(t)
	if err := r.Add(valid("local")); err != nil {
		t.Fatal(err)
	}
	if c := find(t, New(p, nil), "local"); c.Origin != OriginUser {
		t.Errorf("origen %s", c.Origin)
	}
	if err := r.Add(valid("local")); err == nil || !strings.Contains(err.Error(), "update_cluster") {
		t.Errorf("duplicado: %v", err)
	}
	if err := r.Add(valid("test")); err == nil {
		t.Error("debe rechazar un nombre default")
	}
}

func TestAddInvalid(t *testing.T) { // ES_SPEC1_012 / 023
	r, p := newReg(t)
	bad := []Cluster{
		valid("Mal_Nombre"),
		{Name: "a", BootstrapServers: "ssl://a:443,plaintext://b:9092", SchemaRegistryURL: "http://x"},
		{Name: "b", BootstrapServers: "localhost:9092", SchemaRegistryURL: "ftp://registry"},
		{Name: "c", BootstrapServers: "", SchemaRegistryURL: "http://x"},
	}
	for _, c := range bad {
		if err := r.Add(c); err == nil {
			t.Errorf("%+v debía fallar", c)
		}
	}
	if _, err := os.Stat(p); err == nil {
		t.Error("no debe crearse el archivo")
	}
}

func TestAddMissingCAFile(t *testing.T) { // QA-04
	r, p := newReg(t)
	c := valid("ca")
	c.TLSCAFile = filepath.Join(t.TempDir(), "no-existe.pem")
	if err := r.Add(c); err == nil || !strings.Contains(err.Error(), "tls_ca_file") {
		t.Fatalf("debía rechazar CA inexistente: %v", err)
	}
	if _, err := os.Stat(p); err == nil {
		t.Error("no debe crearse el archivo")
	}
}

func TestUpdateAndOverride(t *testing.T) { // ES_SPEC1_013 / 014 / 015
	r, _ := newReg(t)
	if err := r.Update("nada", "x:1", "", ""); err == nil || !strings.Contains(err.Error(), "add_cluster") {
		t.Errorf("inexistente: %v", err)
	}
	if err := r.Update("qa", "localhost:9092", "", ""); err != nil {
		t.Fatal(err)
	}
	c := find(t, r, "qa")
	if c.Origin != OriginOverride || c.BootstrapServers != "localhost:9092" || !strings.Contains(c.SchemaRegistryURL, "ocpqa") {
		t.Errorf("override inesperado: %+v", c)
	}
}

func TestRemove(t *testing.T) { // ES_SPEC1_016 / 017 / 018
	r, _ := newReg(t)
	if err := r.Add(valid("local")); err != nil {
		t.Fatal(err)
	}
	if err := r.Remove("local"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Resolve("local"); err == nil {
		t.Error("local debía desaparecer")
	}
	if err := r.Update("qa", "localhost:9092", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := r.Remove("qa"); err != nil {
		t.Fatal(err)
	}
	if c := find(t, r, "qa"); c.Origin != OriginDefault || strings.HasPrefix(c.BootstrapServers, "localhost") {
		t.Errorf("no restauró: %+v", c)
	}
	if err := r.Remove("test"); err == nil || !strings.Contains(err.Error(), "compañía") {
		t.Errorf("default: %v", err)
	}
}

func TestCorruptFileNotOverwritten(t *testing.T) { // ES_SPEC1_020
	r, p := newReg(t)
	if err := os.WriteFile(p, []byte("{no es json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := r.List(); err == nil || !strings.Contains(err.Error(), p) {
		t.Errorf("list: %v", err)
	}
	if err := r.Add(valid("local")); err == nil {
		t.Error("add debía fallar")
	}
	if b, _ := os.ReadFile(p); string(b) != "{no es json" {
		t.Errorf("se sobrescribió: %s", b)
	}
}

func TestAtomicWriteLeavesNoTemp(t *testing.T) { // ES_SPEC1_019 / 021
	r, p := newReg(t)
	if err := r.Add(valid("local")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p + ".tmp"); err == nil {
		t.Error("quedó el temporal")
	}
	if _, err := os.Stat(p); err != nil {
		t.Error(err)
	}
}

func TestConcurrentUse(t *testing.T) { // DISC-08
	r, _ := newReg(t)
	done := make(chan struct{})
	for i := 0; i < 8; i++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for j := 0; j < 20; j++ {
				_ = r.Add(valid("local"))
				_, _ = r.Resolve("test")
				_ = r.Remove("local")
			}
		}()
	}
	for i := 0; i < 8; i++ {
		<-done
	}
}
