package text

import (
	"math"
	"slices"
	"testing"
)

func TestOHFamily(t *testing.T) {
	for list, want := range map[string]string{
		"monospace":            "monospace",
		"UI-Monospace":         "monospace",
		"system-ui, monospace": "monospace",
		"'My Font', monospace": "My Font",
		"sans-serif":           "",
	} {
		if got := ohFamily(list); got != want {
			t.Errorf("ohFamily(%q) = %q, want %q", list, got, want)
		}
	}
}

func TestOHEqualAdvances(t *testing.T) {
	for _, tc := range []struct {
		name   string
		glyphs []uint16
		widths []float32
		want   bool
	}{
		{"fixed", []uint16{1, 2, 3}, []float32{60, 60, 60}, true},
		{"rounding", []uint16{1, 2}, []float32{60, 60.1}, true},
		{"proportional", []uint16{1, 2}, []float32{27, 91}, false},
		{"wide punctuation", []uint16{1, 2, 3}, []float32{60, 60, 77}, false},
		{"missing glyph", []uint16{1, 0}, []float32{60, 60}, false},
		{"missing width", []uint16{1, 2}, []float32{60}, false},
		{"zero", []uint16{1, 2}, []float32{0, 0}, false},
		{"invalid", []uint16{1, 2}, []float32{60, float32(math.NaN())}, false},
		{"empty", nil, nil, false},
	} {
		if got := ohEqualAdvances(tc.glyphs, tc.widths); got != tc.want {
			t.Errorf("%s: got %t, want %t", tc.name, got, tc.want)
		}
	}
}

func TestOHResolveMono(t *testing.T) {
	for _, tc := range []struct {
		name                string
		system, valid, want uintptr
		loads               int
		released            []uintptr
	}{
		{"use system without loading files", 1, 1, 1, 0, nil},
		{"skip missing and proportional files", 1, 3, 3, 3, []uintptr{2, 1}},
		{"no system face", 0, 2, 2, 2, nil},
		{"retain original if all candidates fail", 1, 99, 1, 4, []uintptr{2, 3, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var released []uintptr
			n := 0
			load := func(path string) uintptr {
				n++
				if n == 1 {
					return 0
				}
				return uintptr(n)
			}
			got := ohResolveMono(tc.system, func(face uintptr) bool { return face == tc.valid }, load, func(face uintptr) { released = append(released, face) })
			if got != tc.want || n != tc.loads || !slices.Equal(released, tc.released) {
				t.Errorf("got face %d, loads %d, released %v", got, n, released)
			}
		})
	}
}

func TestOHMixedFonts(t *testing.T) {
	cache := ohRuneCache{}
	mono := &Font{Size: 11, native: 1, Ascent: 10}
	body := &Font{Size: 11, native: 2, Ascent: 8}
	calls := 0
	fallback := func(r rune) uintptr {
		calls++
		if r != '汉' {
			t.Fatalf("unexpected fallback for %q", r)
		}
		return 3
	}
	for _, base := range []*Font{body, mono, mono, body} {
		for _, r := range "i汉W" {
			got := cache.resolve(base, r, r != '汉', fallback)
			if r != '汉' && got != base {
				t.Errorf("lost primary font for %q", r)
			}
			if r == '汉' && (got.native != 3 || got.Ascent != base.Ascent) {
				t.Errorf("wrong CJK fallback for %d", base.native)
			}
		}
	}
	if calls != 2 {
		t.Fatalf("fallback called %d times, want once per base", calls)
	}
}
