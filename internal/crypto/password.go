package crypto

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	// argon2MemoryKiB allocates 19 MiB per hash (OWASP minimum recommended Argon2id parameter for production).
	argon2MemoryKiB uint32 = 19 * 1024
	// argon2Time is the number of iterations.
	argon2Time uint32 = 2
	// argon2Threads is set to 1 so the semaphore caps peak concurrent memory at 2 * 19 MiB = 38 MiB.
	argon2Threads uint8 = 1
	// argon2SaltLen is the random salt length (16 bytes / 128 bits).
	argon2SaltLen = 16
	// argon2KeyLen is the derived hash output length (32 bytes / 256 bits).
	argon2KeyLen uint32 = 32
	// maxConcurrentHashes caps concurrent Argon2id evaluations to avoid exhausting a 96 MB container during login spikes.
	maxConcurrentHashes = 2
)

// ErrMalformedPasswordHash indicates that a stored PHC string does not conform to Argon2id format.
var ErrMalformedPasswordHash = errors.New("crypto: malformed argon2id password hash")

// PasswordHasher provides concurrency-limited Argon2id password hashing and constant-time verification.
type PasswordHasher struct {
	memory      uint32
	time        uint32
	threads     uint8
	keyLen      uint32
	sem         chan struct{}
	dummyDigest string
}

// NewPasswordHasher creates a hasher with OWASP low-memory parameters (19 MiB, t=2, p=1) and concurrency limit 2.
func NewPasswordHasher() *PasswordHasher {
	return NewPasswordHasherWithLimit(maxConcurrentHashes)
}

// NewPasswordHasherWithLimit allows tests or special deployments to specify the max concurrent hash limit explicitly.
func NewPasswordHasherWithLimit(maxConcurrency int) *PasswordHasher {
	if maxConcurrency < 1 {
		maxConcurrency = 1
	}
	h := &PasswordHasher{
		memory:  argon2MemoryKiB,
		time:    argon2Time,
		threads: argon2Threads,
		keyLen:  argon2KeyLen,
		sem:     make(chan struct{}, maxConcurrency),
	}
	// Precompute a fixed-salt dummy digest for equal-cost checks when a user does not exist, mitigating timing-based enumeration.
	salt := make([]byte, argon2SaltLen)
	hash := argon2.IDKey([]byte("dummy-timing-shield"), salt, h.time, h.memory, h.threads, h.keyLen)
	h.dummyDigest = encodePHC(h.memory, h.time, h.threads, salt, hash)
	return h
}

// Hash produces a standard PHC-formatted Argon2id password hash string.
func (h *PasswordHasher) Hash(ctx context.Context, password string) (string, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()

	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("crypto: generate password salt: %w", err)
	}
	sum := argon2.IDKey([]byte(password), salt, h.time, h.memory, h.threads, h.keyLen)
	return encodePHC(h.memory, h.time, h.threads, salt, sum), nil
}

// Verify compares a plaintext password against a PHC-encoded Argon2id hash in constant time.
func (h *PasswordHasher) Verify(ctx context.Context, password, encodedHash string) (bool, error) {
	mem, iterations, threads, salt, expectedHash, err := decodePHC(encodedHash)
	if err != nil {
		return false, err
	}
	if err := h.acquire(ctx); err != nil {
		return false, err
	}
	defer h.release()

	actualHash := argon2.IDKey([]byte(password), salt, iterations, mem, threads, uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}

// VerifyDummy runs an equivalent-cost Argon2id check when an account is missing or has no password, mitigating timing enumeration.
func (h *PasswordHasher) VerifyDummy(ctx context.Context, password string) {
	_, _ = h.Verify(ctx, password, h.dummyDigest)
}

func (h *PasswordHasher) acquire(ctx context.Context) error {
	select {
	case h.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *PasswordHasher) release() {
	<-h.sem
}

func encodePHC(memory, iterations uint32, threads uint8, salt, hash []byte) string {
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, iterations, threads, b64Salt, b64Hash)
}

func decodePHC(encoded string) (memory, iterations uint32, threads uint8, salt, hash []byte, err error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return 0, 0, 0, nil, nil, ErrMalformedPasswordHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return 0, 0, 0, nil, nil, ErrMalformedPasswordHash
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil {
		return 0, 0, 0, nil, nil, ErrMalformedPasswordHash
	}
	// Guard against crafted hashes with excessive memory/iteration/thread parameters causing OOM or CPU DoS.
	if memory < 1024 || memory > 256*1024 || iterations < 1 || iterations > 20 || threads < 1 || threads > 16 {
		return 0, 0, 0, nil, nil, ErrMalformedPasswordHash
	}
	salt, err = base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return 0, 0, 0, nil, nil, ErrMalformedPasswordHash
	}
	hash, err = base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil || len(hash) == 0 {
		return 0, 0, 0, nil, nil, ErrMalformedPasswordHash
	}
	return memory, iterations, threads, salt, hash, nil
}
