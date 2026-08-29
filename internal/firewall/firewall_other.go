//go:build !windows

package firewall

// EnsureAllowed is a no-op on non-Windows platforms.
func EnsureAllowed(_ int) error { return nil }

// RemoveRule is a no-op on non-Windows platforms.
func RemoveRule() {}
