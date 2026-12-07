//go:build linux && arm && purego && gtk3 && !android && !server

package application

import (
	"testing"
	"unsafe"
)

func TestGTK3ARMABI(t *testing.T) {
	var button _Ctype_GdkEventButton
	var key _Ctype_GdkEventKey
	var configure _Ctype_GdkEventConfigure
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"gsize", unsafe.Sizeof(_Ctype_gsize(0)), 4},
		{"gssize", unsafe.Sizeof(_Ctype_gssize(0)), 4},
		{"GType", unsafe.Sizeof(_Ctype_GType(0)), 4},
		{"GdkEvent", unsafe.Sizeof(_Ctype_GdkEvent{}), 88},
		{"GdkEventButton", unsafe.Sizeof(button), 64},
		{"GdkEventButton.x", unsafe.Offsetof(button.x), 16},
		{"GdkEventButton.button", unsafe.Offsetof(button.button), 40},
		{"GdkEventButton.x_root", unsafe.Offsetof(button.x_root), 48},
		{"GdkEventKey", unsafe.Sizeof(key), 36},
		{"GdkEventKey.keyval", unsafe.Offsetof(key.keyval), 20},
		{"GdkEventConfigure", unsafe.Sizeof(configure), 28},
		{"GdkEventConfigure.x", unsafe.Offsetof(configure.x), 12},
		{"GValue", unsafe.Sizeof(_Ctype_GValue{}), 24},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %d, want %d", tt.name, tt.got, tt.want)
		}
	}
}
