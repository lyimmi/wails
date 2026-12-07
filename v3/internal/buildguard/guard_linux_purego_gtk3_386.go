//go:build linux && 386 && purego && gtk3 && !android && !server

package buildguard

// The 386 purego FFI can enter WebKit with an unaligned stack.
var _ = linux_386_purego_gtk3_is_not_supported
