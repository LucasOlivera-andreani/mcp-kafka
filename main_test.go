package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Los flags de conexión removidos deben hacer fallar el arranque (SPEC-2-AC4).
func TestRemovedFlagsFailStartup(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "mcp-kafka-test")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, f := range []string{"--bootstrap-servers=localhost:9092", "--schema-registry-url=http://x", "--tls-ca-file=x.pem", "--username=u", "--password=p", "--sasl-mechanism=PLAIN"} {
		cmd := exec.Command(bin, f)
		cmd.Env = os.Environ()
		if err := cmd.Run(); err == nil {
			t.Errorf("el flag %s debería hacer fallar el arranque", f)
		}
	}
}
