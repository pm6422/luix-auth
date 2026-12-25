package oidcprovider

import (
	"testing"
	"time"
)

func TestShouldRotateRefreshToken(t *testing.T) {
	base := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	exp := base.Add(10 * 24 * time.Hour)

	cases := []struct {
		name     string
		elapsed  time.Duration
		rotate   bool
		isPublic bool
		want     bool
	}{
		{"confidential below 70%", 6 * 24 * time.Hour, true, false, false},
		{"confidential at 69.9%", 6*24*time.Hour + 23*time.Hour, true, false, false},
		{"confidential at exactly 70%", 7 * 24 * time.Hour, true, false, true},
		{"confidential above 70%", 9 * 24 * time.Hour, true, false, true},
		{"confidential disabled above 70%", 9 * 24 * time.Hour, false, false, false},
		{"public client always rotates", time.Minute, false, true, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ShouldRotateRefreshToken(base, exp, base.Add(tc.elapsed), tc.rotate, tc.isPublic)
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsRefreshTokenReplay(t *testing.T) {
	now := time.Now().UTC()
	within := now.Add(-5 * time.Second)
	expired := now.Add(-15 * time.Second)

	if IsRefreshTokenReplay(nil, now) {
		t.Fatal("unrotated token must not be flagged as replay")
	}
	if IsRefreshTokenReplay(&within, now) {
		t.Fatal("token rotated within grace window must not be flagged as replay")
	}
	if !IsRefreshTokenReplay(&expired, now) {
		t.Fatal("token rotated beyond grace window must be flagged as replay")
	}
}
