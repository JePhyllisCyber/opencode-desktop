package ssrf

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsBlockedHost(t *testing.T) {
	tests := []struct {
		host         string
		blockPrivate bool
		blocked      bool
	}{
		// Always-blocked ranges.
		{"127.0.0.1", false, true},
		{"localhost", false, true},
		{"169.254.169.254", false, true}, // cloud metadata (link-local)
		{"0.0.0.0", false, true},        // unspecified
		{"::1", false, true},            // IPv6 loopback

		// blockPrivate governs RFC1918 only.
		{"10.0.0.1", false, false},
		{"10.0.0.1", true, true},
		{"192.168.1.1", true, true},

		// A public IP is never blocked.
		{"8.8.8.8", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			blocked, _ := IsBlockedHost(tt.host, tt.blockPrivate)
			assert.Equal(t, tt.blocked, blocked)
		})
	}
}

func TestIsBlockedHost_Unresolvable(t *testing.T) {
	// An unresolvable host must NOT be reported as blocked — the caller lets the
	// real request proceed so a real DNS/connection error surfaces.
	blocked, _ := IsBlockedHost("this-host-definitely-does-not-exist.invalid", false)
	assert.False(t, blocked)
}

func TestIsBlockedAddr(t *testing.T) {
	blocked, _ := IsBlockedAddr("127.0.0.1:8080", false)
	assert.True(t, blocked)
	blocked, _ = IsBlockedAddr("8.8.8.8:443", false)
	assert.False(t, blocked)
}
