package identity

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateSaveAndLoadKeypair(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "keypair.json")

	kp, err := GenerateKeypair()
	if err != nil {
		t.Fatalf("GenerateKeypair failed: %v", err)
	}
	if kp.PrivateKey == [32]byte{} || kp.PublicKey == [32]byte{} {
		t.Fatal("expected non-zero X25519 keys")
	}

	if err := SaveKeypair(kp, path); err != nil {
		t.Fatalf("SaveKeypair failed: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Fatalf("expected keypair file permissions 0600, got %04o", perm)
	}

	loaded, err := LoadKeypair(path)
	if err != nil {
		t.Fatalf("LoadKeypair failed: %v", err)
	}
	if loaded.PrivateKey != kp.PrivateKey || loaded.PublicKey != kp.PublicKey {
		t.Fatal("loaded keypair does not match saved keypair")
	}
}

func TestLoadOrCreateKeypairDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keypair.json")

	first, created, err := LoadOrCreateKeypair(path)
	if err != nil {
		t.Fatalf("first LoadOrCreateKeypair failed: %v", err)
	}
	if !created {
		t.Fatal("expected created=true on first call")
	}

	second, created, err := LoadOrCreateKeypair(path)
	if err != nil {
		t.Fatalf("second LoadOrCreateKeypair failed: %v", err)
	}
	if created {
		t.Fatal("expected created=false on second call")
	}
	if second.PublicKey != first.PublicKey || second.PrivateKey != first.PrivateKey {
		t.Fatal("expected existing keypair to be preserved")
	}
}
