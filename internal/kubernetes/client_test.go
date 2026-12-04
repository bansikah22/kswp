package kubernetes

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewClientRejectsMalformedExplicitKubeconfig(t *testing.T) {
	kubeconfig := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(kubeconfig, []byte("not: [valid"), 0o600); err != nil {
		t.Fatalf("failed to write kubeconfig: %v", err)
	}

	t.Setenv("KUBECONFIG", kubeconfig)
	if _, err := NewClient(); err == nil {
		t.Fatal("expected malformed explicit KUBECONFIG to fail")
	}
}

func TestNewClientRejectsMissingExplicitKubeconfig(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-config")
	t.Setenv("KUBECONFIG", missing)
	if _, err := NewClient(); err == nil {
		t.Fatal("expected missing explicit KUBECONFIG to fail")
	}
}

func TestNewClientUsesExplicitKubeconfig(t *testing.T) {
	tempDir := t.TempDir()
	kubeconfig := filepath.Join(tempDir, "config")
	content := []byte(`apiVersion: v1
kind: Config
clusters:
  - name: test
    cluster:
      server: https://127.0.0.1:7555
contexts:
  - name: test
    context:
      cluster: test
      user: test
current-context: test
users:
  - name: test
    user:
      token: test-only
`)
	if err := os.WriteFile(kubeconfig, content, 0o600); err != nil {
		t.Fatalf("failed to write kubeconfig: %v", err)
	}

	t.Setenv("KUBECONFIG", kubeconfig)
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient returned an error: %v", err)
	}
	if client == nil || client.Clientset() == nil {
		t.Fatal("NewClient returned a nil clientset")
	}
}
