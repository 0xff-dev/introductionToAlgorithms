package leetcode

import "testing"

func TestAuthenticationManager(t *testing.T) {
	manager := Constructor1797(5)
	manager.Generate("keep", 1)
	manager.Generate("gone", 2)
	manager.Renew("keep", 5)
	manager.Renew("gone", 7)
	if got := manager.CountUnexpiredTokens(8); got != 1 {
		t.Fatalf("count at 8 = %d, want only the token renewed before expiry", got)
	}
	if got := manager.CountUnexpiredTokens(10); got != 0 {
		t.Fatalf("count at the renewed token's expiration time = %d, want 0", got)
	}
}
