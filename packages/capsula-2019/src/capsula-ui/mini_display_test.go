// SPDX-License-Identifier: MIT
package main

import (
	"math"
	"testing"
	"time"
)

func TestMiniClockMapping(t *testing.T) {
	var seen [30]bool
	for _, n := range miniClockMap {
		if n < 0 || n >= 30 || seen[n] {
			t.Fatal("invalid channel map")
		}
		seen[n] = true
	}
	frame, ok := miniClockFrame("2223", [2]byte{1, 1})
	if !ok {
		t.Fatal("clock rejected")
	}
	// Read-only observation of the stock device, 22:23, no test writes.
	want := [30]byte{1, 1, 1, 1, 0, 1, 1, 0, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 0, 1, 0, 1, 1, 1, 1, 1, 0, 1, 0}
	if frame != want {
		t.Fatalf("mapping differs from stock: %v", frame)
	}
	for _, s := range []string{"", "123", "12345", "12x4", "1:34"} {
		if _, ok := miniClockFrame(s, [2]byte{}); ok {
			t.Fatal("invalid clock accepted")
		}
	}
}

func TestMiniVUHorizontalGlyphs(t *testing.T) {
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if miniVUBand(0, v) != 0 {
			t.Fatal("invalid or silent audio lit display")
		}
	}
	if miniVUMasks[miniVUBand(0, .25)] != 0x40 ||
		miniVUMasks[miniVUBand(0, .90)] != 0x49 {
		t.Fatal("wave must use horizontal segments only")
	}
}

func TestMiniVUHistory(t *testing.T) {
	now := time.Unix(100, 0)
	var h miniVUHistory
	if got := h.frame(now, 0, false); got != [30]byte{} {
		t.Fatal("silent frame")
	}
	h.frame(now.Add(40*time.Millisecond), 1, false)
	if level := h.delayedLevel(now.Add(40*time.Millisecond), now.Add(20*time.Millisecond)); math.Abs(level-.5) > 1e-9 {
		t.Fatal("history does not interpolate real samples", level)
	}
	if got := h.frame(now.Add(2*time.Second), 0, false); got != [30]byte{} {
		t.Fatal("stale level lit display")
	}
}

func TestMiniVUSmoothWave(t *testing.T) {
	now := time.Unix(100, 0)
	var h miniVUHistory
	h.frame(now, 0, false)
	got := h.frame(now.Add(40*time.Millisecond), 1, false)
	want := miniSegmentFrame([4]byte{0, 0x49, 0x49, 0}, [2]byte{})
	if got != want {
		t.Fatal("wave did not start with a symmetric inner accent")
	}
	peak := h.columns[1]
	h.frame(now.Add(80*time.Millisecond), 0, false)
	if h.columns[1] <= peak*.65 || h.columns[1] >= peak {
		t.Fatal("falling tail is not smooth", h.columns)
	}
	h.frame(now.Add(120*time.Millisecond), 0, false)
	if h.columns[0] <= 0 || h.columns[0] != h.columns[3] || h.columns[1] != h.columns[2] {
		t.Fatal("pulse did not travel symmetrically from the centre", h.columns)
	}
	for i := 4; i < 90; i++ {
		frame := h.frame(now.Add(time.Duration(i)*40*time.Millisecond), 0, false)
		if i == 89 && frame != [30]byte{} {
			t.Fatal("tail did not settle to silence")
		}
	}
}

func TestMiniVUHysteresis(t *testing.T) {
	if miniVUBand(1, .49) != 1 || miniVUBand(2, .47) != 2 {
		t.Fatal("threshold chatter")
	}
	if miniVUBand(1, .53) != 2 || miniVUBand(2, .44) != 1 {
		t.Fatal("real transition suppressed")
	}
	if miniVUBand(2, math.NaN()) != 0 || miniVUBand(2, 0) != 0 {
		t.Fatal("invalid or silent level not cleared")
	}
}

func TestMiniArbiterPacket(t *testing.T) {
	frame := miniSegmentFrame([4]byte{8, 28, 92, 127}, [2]byte{})
	p, err := miniArbiterPacket(frame, true, false)
	if err != nil || string(p[:4]) != "CDV1" || p[4] != 1 {
		t.Fatal("bad arbiter packet")
	}
	for i, on := range frame {
		if p[8+i] != on {
			t.Fatal("segment order changed")
		}
	}
	p, err = miniArbiterPacket([30]byte{}, false, false)
	if err != nil || p[4] != 0 {
		t.Fatal("native release lost")
	}
	frame[0] = 2
	if _, err = miniArbiterPacket(frame, true, false); err == nil {
		t.Fatal("invalid segment accepted")
	}
}

// Dense sustained music must retain headroom for actual accents. The same
// relative beat should be visible on a quieter master as on a loud one.
func TestMiniVUSustainedMusic(t *testing.T) {
	for _, base := range []float64{.04, .35, .65} {
		var h miniVUHistory
		now := time.Unix(100, 0)
		for i := 0; i < 150; i++ {
			h.frame(now, base, false)
			now = now.Add(40 * time.Millisecond)
		}
		if h.bands != [4]int{1, 1, 1, 1} {
			t.Fatalf("steady RMS %v, bands %v", base, h.bands)
		}
		for i := 0; i < 5; i++ {
			h.frame(now, 1.45*base, false)
			now = now.Add(40 * time.Millisecond)
		}
		if h.bands != [4]int{2, 2, 2, 2} {
			t.Fatalf("accent at %v, bands %v", base, h.bands)
		}
		for i := 0; i < 10; i++ {
			h.frame(now, base, false)
			now = now.Add(40 * time.Millisecond)
		}
		if h.bands[0] == 2 || h.bands[1] == 2 {
			t.Fatalf("accent latched at %v: %v", base, h.bands)
		}
	}
}

func TestMiniSegmentLevels(t *testing.T) {
	var h miniVUHistory
	now := time.Unix(100, 0)
	h.frame(now, 0, true)
	var peak [30]byte
	for i := 1; i <= 6; i++ {
		peak = h.frame(now.Add(time.Duration(i)*40*time.Millisecond), .7, true)
		for digit, start := range miniDigitStart {
			mid, top, bottom := peak[miniClockMap[start+6]], peak[miniClockMap[start]], peak[miniClockMap[start+3]]
			if mid < top || top < bottom {
				t.Fatalf("display row order: %d/%d/%d", mid, top, bottom)
			}
			mirror := miniDigitStart[3-digit]
			for seg := 0; seg < 7; seg++ {
				v := peak[miniClockMap[start+seg]]
				if v != peak[miniClockMap[mirror+seg]] || (seg != 0 && seg != 3 && seg != 6 && v != 0) {
					t.Fatal("wave geometry")
				}
			}
		}
		if i == 1 {
			start := miniDigitStart[1]
			top, bottom := peak[miniClockMap[start]], peak[miniClockMap[start+3]]
			if !(bottom > 0 && bottom < top && top < 255) || peak[miniClockMap[6]] != 0 {
				t.Fatalf("first accent: %v", peak)
			}
		}
	}
	if peak[miniClockMap[0]] == 0 {
		t.Fatal("outer accents never reached edges")
	}
	p, err := miniArbiterPacket(peak, true, true)
	if err != nil || string(p[:4]) != "CDV2" || p[4] != 1 || string(p[8:38]) != string(peak[:]) {
		t.Fatal("graded payload lost")
	}
	for i := 7; i <= 60; i++ {
		peak = h.frame(now.Add(time.Duration(i)*40*time.Millisecond), 0, true)
	}
	if peak != [30]byte{} {
		t.Fatal("silence did not fade out")
	}
}
