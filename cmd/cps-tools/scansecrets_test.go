package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCanaryDetected(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "secrets", "canary.pem"))
	if err != nil {
		t.Fatal(err)
	}
	if !rePrivateKey.Match(data) {
		t.Fatal("scanner must detect the canary private key")
	}
	if rePrivateKey.Match([]byte("just some text, no keys")) {
		t.Fatal("scanner must not flag clean text")
	}
}

func TestScanSecretsRepoClean(t *testing.T) {
	if err := scanSecrets([]string{"--root", ".."}); err != nil {
		t.Fatalf("repo must pass scan-secrets (canary allowlisted): %v", err)
	}
}
