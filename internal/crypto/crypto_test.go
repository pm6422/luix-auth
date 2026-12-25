package crypto

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCipherRoundTrip(t *testing.T) {
	c, err := NewCipher("test-master-secret-at-least-32-bytes")
	if err != nil {
		t.Fatalf("NewCipher: %v", err)
	}
	plain := "super-secret-connector-config-\u4e2d\u6587"
	enc, err := c.Encrypt(plain)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if enc == plain {
		t.Fatal("ciphertext must differ from plaintext")
	}
	dec, err := c.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if dec != plain {
		t.Fatalf("got %q, want %q", dec, plain)
	}

	// Empty strings should remain empty.
	if out, err := c.Encrypt(""); err != nil || out != "" {
		t.Fatalf("empty encrypt got (%q, %v)", out, err)
	}
	if _, err := c.Decrypt("not-valid-base64!!!"); err == nil {
		t.Fatal("expected error decrypting garbage")
	}
}

func TestDeriveKeyDeterministicAndIsolated(t *testing.T) {
	master := bytes.Repeat([]byte{0x42}, 32)
	k1, err := DeriveKey(master, "oidc-crypto-key", 32)
	if err != nil {
		t.Fatalf("DeriveKey: %v", err)
	}
	k2, err := DeriveKey(master, "oidc-crypto-key", 32)
	if err != nil {
		t.Fatalf("DeriveKey repeat: %v", err)
	}
	kOther, err := DeriveKey(master, "other-purpose", 32)
	if err != nil {
		t.Fatalf("DeriveKey other: %v", err)
	}
	if !bytes.Equal(k1, k2) {
		t.Fatal("expected deterministic HKDF output")
	}
	if bytes.Equal(k1, kOther) {
		t.Fatal("expected distinct output for different info labels")
	}
	if _, err := DeriveKey([]byte("short"), "info", 32); err == nil {
		t.Fatal("expected error for short masterKey")
	}
}

func TestPasswordHasherArgon2id(t *testing.T) {
	h := NewPasswordHasher()
	ctx := context.Background()

	hash, err := h.Hash(ctx, "CorrectHorseBatteryStaple!9")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("unexpected PHC format: %s", hash)
	}

	ok, err := h.Verify(ctx, "CorrectHorseBatteryStaple!9", hash)
	if err != nil || !ok {
		t.Fatalf("Verify right password: ok=%v err=%v", ok, err)
	}
	ok, err = h.Verify(ctx, "WrongPassword!", hash)
	if err != nil || ok {
		t.Fatalf("Verify wrong password: ok=%v err=%v", ok, err)
	}

	// VerifyDummy should not panic.
	h.VerifyDummy(ctx, "anything")

	// Malformed or invalid PHC strings should be rejected immediately.
	for _, bad := range []string{
		"",
		"$argon2i$v=19$m=19456,t=2,p=1$YWJj$ZGVm",
		"$argon2id$v=19$m=999999999,t=2,p=1$YWJj$ZGVm",
		"$2a$10$legacybcrypt",
	} {
		if _, err := h.Verify(ctx, "pw", bad); !errors.Is(err, ErrMalformedPasswordHash) {
			t.Errorf("expected ErrMalformedPasswordHash for %q, got %v", bad, err)
		}
	}
}

func TestPasswordHasherRespectsCanceledContext(t *testing.T) {
	h := NewPasswordHasherWithLimit(1)
	// Fill the semaphore to simulate concurrent queueing.
	h.sem <- struct{}{}
	defer func() { <-h.sem }()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	if _, err := h.Hash(ctx, "pw"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
}

func TestRandomTokenAndSHA256(t *testing.T) {
	if _, err := RandomToken(16); err == nil {
		t.Fatal("expected error for < 32 bytes token")
	}
	tok1, err := RandomToken(32)
	if err != nil {
		t.Fatalf("RandomToken: %v", err)
	}
	tok2, err := RandomToken(32)
	if err != nil {
		t.Fatalf("RandomToken: %v", err)
	}
	if tok1 == tok2 {
		t.Fatal("random tokens must be unique")
	}
	digest := SHA256Hex(tok1)
	if !VerifySHA256Hex(tok1, digest) {
		t.Fatal("VerifySHA256Hex should return true for matching token")
	}
	if VerifySHA256Hex(tok2, digest) || VerifySHA256Hex("", digest) {
		t.Fatal("VerifySHA256Hex should return false for non-matching/empty token")
	}
}

func TestGenerateAndParseES384Key(t *testing.T) {
	k, err := GenerateES384Key()
	if err != nil {
		t.Fatalf("GenerateES384Key: %v", err)
	}
	if k.Alg != "ES384" || k.KID == "" {
		t.Fatalf("unexpected generated key metadata: alg=%s kid=%s", k.Alg, k.KID)
	}
	parsedPriv, err := ParseECPrivateKeyPEM(k.PrivateKeyPEM)
	if err != nil {
		t.Fatalf("ParseECPrivateKeyPEM: %v", err)
	}
	if !parsedPriv.Equal(k.PrivateKey) {
		t.Fatal("round-tripped EC private key mismatch")
	}
	pubJWK, err := ParsePublicJWK(k.PublicJWKJSON)
	if err != nil {
		t.Fatalf("ParsePublicJWK: %v", err)
	}
	if pubJWK.KeyID != k.KID || pubJWK.Algorithm != "ES384" || !pubJWK.IsPublic() {
		t.Fatalf("unexpected public JWK: %+v", pubJWK)
	}
}
