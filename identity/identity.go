package identity

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/curve25519"
)

// Keypair holds a Noise-compatible X25519 keypair.
type Keypair struct {
	PrivateKey [32]byte
	PublicKey  [32]byte
}

// GenerateKeypair creates a new X25519 keypair.
func GenerateKeypair() (*Keypair, error) {
	var priv [32]byte
	if _, err := rand.Read(priv[:]); err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	pub, err := curve25519.X25519(priv[:], curve25519.Basepoint)
	if err != nil {
		return nil, fmt.Errorf("failed to derive public key: %w", err)
	}

	var pub32 [32]byte
	copy(pub32[:], pub)

	return &Keypair{
		PrivateKey: priv,
		PublicKey:  pub32,
	}, nil
}

// SaveKeypair stores the keypair as JSON with owner-only (0600) permissions.
func SaveKeypair(kp *Keypair, path string) error {
	if kp == nil {
		return errors.New("cannot save nil keypair")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("failed to create keypair directory: %w", err)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}

	encErr := json.NewEncoder(f).Encode(kp)
	closeErr := f.Close()
	if encErr != nil {
		return encErr
	}
	return closeErr
}

// DefaultKeypairPath returns the default per-user path for keypair.json.
func DefaultKeypairPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		dir := ".msg-sdk"
		_ = os.MkdirAll(dir, 0700)
		return filepath.Join(dir, "keypair.json")
	}

	dir := filepath.Join(home, ".msg-sdk")
	_ = os.MkdirAll(dir, 0700)
	return filepath.Join(dir, "keypair.json")
}

// LoadKeypair loads a keypair from a JSON file.
func LoadKeypair(path string) (*Keypair, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var kp Keypair
	if err := json.NewDecoder(f).Decode(&kp); err != nil {
		return nil, err
	}
	return &kp, nil
}

// LoadOrCreateKeypair loads an existing keypair from path, or generates and
// saves a new one if the file does not exist.
func LoadOrCreateKeypair(path string) (*Keypair, bool, error) {
	kp, err := LoadKeypair(path)
	if err == nil {
		return kp, false, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}

	kp, err = GenerateKeypair()
	if err != nil {
		return nil, false, err
	}
	if err := SaveKeypair(kp, path); err != nil {
		return nil, false, err
	}
	return kp, true, nil
}
