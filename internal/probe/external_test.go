package probe

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExternalCheckCoercesVars(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.sh")
	script := "#!/bin/sh\necho '{\"ok\":true,\"vars\":{\"STATUS\":201,\"RESPONSE_TIME\":12.0,\"CUSTOM\":3.5,\"WHOLE\":9.0,\"TEXT\":\"x\"}}'\n"
	werr := os.WriteFile(path, []byte(script), 0o755) //nolint:gosec // scripts must be executable
	if werr != nil {
		t.Fatal(werr)
	}
	if err := RegisterExternal("ext-probe", path); err != nil {
		t.Fatal(err)
	}
	p, err := Get("ext-probe")
	if err != nil {
		t.Fatal(err)
	}
	vars, err := p.Check(context.Background(), "t", 5*time.Second)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if _, isInt := vars["STATUS"].(int); !isInt {
		t.Errorf("STATUS type = %T, want int", vars["STATUS"])
	}
	if _, isI64 := vars["RESPONSE_TIME"].(int64); !isI64 {
		t.Errorf("RESPONSE_TIME type = %T, want int64", vars["RESPONSE_TIME"])
	}
	f, ok := vars["CUSTOM"].(float64)
	if !ok || f != 3.5 {
		t.Errorf("CUSTOM = %v (%T), want float64 3.5", vars["CUSTOM"], vars["CUSTOM"])
	}
	if _, isI64 := vars["WHOLE"].(int64); !isI64 {
		t.Errorf("WHOLE type = %T, want int64", vars["WHOLE"])
	}
}

func TestExternalCheckFailureResult(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fail.sh")
	werr := os.WriteFile(path, []byte("#!/bin/sh\necho '{\"ok\":false}'\n"), 0o755) //nolint:gosec // script must be executable
	if werr != nil {
		t.Fatal(werr)
	}
	if err := RegisterExternal("ext-fail", path); err != nil {
		t.Fatal(err)
	}
	p, _ := Get("ext-fail")
	_, err := p.Check(context.Background(), "t", time.Second)
	if err == nil || err.Error() != "check failed" {
		t.Fatalf("want default check failed error, got: %v", err)
	}
}

func TestExternalRegisterErrors(t *testing.T) {
	if err := RegisterExternal("", "x"); err == nil {
		t.Error("empty id must fail")
	}
	if err := RegisterExternal("missing-path", "/nonexistent/x.sh"); err == nil {
		t.Error("missing path must fail")
	}
}
