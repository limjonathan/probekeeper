package plugin

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const probeScript = `#!/bin/sh
cat > /dev/stdin >/dev/null 2>&1 || true
read -r SPEC
TARGET=$(printf '%s' "$SPEC" | grep -o '"target":"[^"]*"' | head -1)
if [ "$TARGET" = '"target":"fail"' ]; then
  echo '{"ok":false,"error":"simulated failure"}'
  exit 0
fi
echo "{\"ok\":true,\"vars\":{\"STATUS\":200,\"RESPONSE_TIME\":12,\"BODY\":\"hi\"}}"
`

func writeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunProbeSuccessAndFailure(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh available")
	}
	path := writeScript(t, t.TempDir(), "probe.sh", "#!/bin/sh\nread -r SPEC\ncase \"$SPEC\" in *'\"target\":\"fail\"'*) echo '{\"ok\":false,\"error\":\"simulated\"}'; exit 0;; esac\necho '{\"ok\":true,\"vars\":{\"STATUS\":200}}'\n")
	res, err := RunProbe(context.Background(), path, ProbeSpec{Target: "anything", TimeoutMS: 5000})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !res.OK || res.Vars["STATUS"] != float64(200) {
		t.Errorf("result = %+v", res)
	}
	res, err = RunProbe(context.Background(), path, ProbeSpec{Target: "fail", TimeoutMS: 5000})
	if err != nil {
		t.Fatal(err)
	}
	if res.OK || res.Error != "simulated" {
		t.Errorf("failure result = %+v", res)
	}
}

func TestRunProbeNonZeroExit(t *testing.T) {
	path := writeScript(t, t.TempDir(), "boom.sh", "#!/bin/sh\necho exploding >&2\nexit 3\n")
	_, err := RunProbe(context.Background(), path, ProbeSpec{Target: "x", TimeoutMS: 5000})
	if err == nil || !strings.Contains(err.Error(), "exploding") {
		t.Fatalf("expected stderr in error: %v", err)
	}
	if !strings.Contains(err.Error(), filepath.Base(path)) {
		t.Errorf("error should name plugin: %v", err)
	}
}

func TestRunProbeInvalidJSON(t *testing.T) {
	path := writeScript(t, t.TempDir(), "garbage.sh", "#!/bin/sh\necho 'this is not json'\n")
	_, err := RunProbe(context.Background(), path, ProbeSpec{Target: "x", TimeoutMS: 5000})
	if err == nil || !strings.Contains(err.Error(), "invalid JSON") {
		t.Fatalf("expected invalid JSON error: %v", err)
	}
}

func TestRunProbeTimeout(t *testing.T) {
	path := writeScript(t, t.TempDir(), "slow.sh", "#!/bin/sh\nsleep 5\n")
	start := time.Now()
	_, err := RunProbe(context.Background(), path, ProbeSpec{Target: "x", TimeoutMS: 200})
	if err == nil {
		t.Fatal("timeout must error")
	}
	if time.Since(start) > 4*time.Second {
		t.Error("timeout not enforced promptly")
	}
}

func TestSendAlertReceivesPayload(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "got.json")
	script := "#!/bin/sh\ncat > " + outFile + "\n"
	path := writeScript(t, t.TempDir(), "alert.sh", script)
	err := SendAlert(context.Background(), path, AlertPayload{Service: "api", Title: "down", Body: "x", Severity: "down"})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	data, _ := os.ReadFile(outFile)
	var got AlertPayload
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("payload invalid: %v (%s)", err, data)
	}
	if got.Service != "api" || got.Severity != "down" {
		t.Errorf("payload = %+v", got)
	}
}

func TestSendAlertFailurePropagates(t *testing.T) {
	path := writeScript(t, t.TempDir(), "noisy.sh", "#!/bin/sh\necho cannot connect >&2\nexit 1\n")
	if err := SendAlert(context.Background(), path, AlertPayload{}); err == nil {
		t.Fatal("expected error from failing alert plugin")
	}
}
