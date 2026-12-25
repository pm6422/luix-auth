package oidcprovider

import "time"

// RefreshGraceWindow is the grace period during which a rotated refresh token may be retried concurrently,
// preventing simultaneous refreshes across multiple browser tabs from triggering false replay revocation.
const RefreshGraceWindow = 10 * time.Second

// ShouldRotateRefreshToken reports whether the refresh token should be rotated on this refresh request.
// Rules align with Logto:
//   - Public clients (SPA / Native) always rotate on every refresh;
//   - Confidential clients with rotation enabled rotate only after >= 70% of the token lifetime has elapsed,
//     balancing security with multi-instance stability.
func ShouldRotateRefreshToken(createdAt, expiresAt, now time.Time, rotateEnabled, isPublicClient bool) bool {
	if isPublicClient {
		return true
	}
	if !rotateEnabled {
		return false
	}
	total := expiresAt.Sub(createdAt)
	if total <= 0 {
		return true
	}
	elapsed := now.Sub(createdAt)
	return elapsed*100 >= total*70
}

// IsRefreshTokenReplay reports whether using an already-rotated refresh token (rotated_at != nil) constitutes a replay attack.
func IsRefreshTokenReplay(rotatedAt *time.Time, now time.Time) bool {
	if rotatedAt == nil {
		return false
	}
	return now.Sub(*rotatedAt) > RefreshGraceWindow
}
