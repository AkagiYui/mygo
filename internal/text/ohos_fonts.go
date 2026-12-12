package text

import "math"

// Keep the OpenHarmony font selection rules independent of native drawing
// so the same cases run on the desktop test hosts.
func ohFamily(list string) string {
	for _, f := range familyList(list) {
		switch generic(f) {
		case "monospace":
			// A concrete name can silently resolve to the proportional UI face.
			return "monospace"
		case "":
			return f
		}
	}
	return ""
}

func ohEqualAdvances(glyphs []uint16, widths []float32) bool {
	if len(widths) == 0 || len(glyphs) != len(widths) {
		return false
	}
	lo, hi := widths[0], widths[0]
	for i, w := range widths {
		if glyphs[i] == 0 || !(w > 0) || math.IsInf(float64(w), 1) {
			return false
		}
		lo, hi = min(lo, w), max(hi, w)
	}
	return hi-lo < 0.5
}

// Keep the requested style when possible. If the system alias was
// overridden, try known system files. Retain the original as a last resort.
func ohResolveMono(face uintptr, fixed func(uintptr) bool, load func(string) uintptr, release func(uintptr)) uintptr {
	if face != 0 && fixed(face) {
		return face
	}
	for _, path := range []string{
		"/system/fonts/NotoSansMono[wdth,wght].ttf",
		"/system/fonts/NotoSansMono-Regular.ttf",
		"/system/fonts/DroidSansMono.ttf",
		"/system/fonts/RobotoMono-Regular.ttf",
	} {
		candidate := load(path)
		if candidate == 0 {
			continue
		}
		if fixed(candidate) {
			if face != 0 {
				release(face)
			}
			return candidate
		}
		release(candidate)
	}
	return face
}

// A fallback's metrics and face depend on the primary font. The same rune
// can occur in proportional UI text and a terminal on the same page.
type ohRuneKey struct {
	base *Font
	r    rune
}

type ohRuneCache map[ohRuneKey]*Font

func (c ohRuneCache) resolve(base *Font, r rune, mapped bool, fallback func(rune) uintptr) *Font {
	if mapped {
		return base
	}
	key := ohRuneKey{base, r}
	if f := c[key]; f != nil {
		return f
	}
	f := base
	if tf := fallback(r); tf != 0 {
		f = &Font{Size: base.Size, native: tf, Ascent: base.Ascent, Descent: base.Descent, LineGap: base.LineGap}
	}
	c[key] = f
	return f
}
