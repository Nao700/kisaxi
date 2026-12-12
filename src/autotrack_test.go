package main

import "testing"

func TestSanitizeAutoTrack(t *testing.T) {
	in := []AutoTrackEntry{
		{Call: " ja1abc-9 ", Follow: true, Track: true, Color: "#FF00AA"},
		{Call: "JA1ABC-9", Follow: true}, // 重複
		{Call: "  "},                     // 空
		{Call: "jr2*", Color: "red"},     // 不正な色は自動色へ
	}
	got := sanitizeAutoTrack(in)
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2: %+v", len(got), got)
	}
	if got[0].Call != "JA1ABC-9" || got[0].Color != "#ff00aa" || !got[0].Follow {
		t.Errorf("entry0 = %+v", got[0])
	}
	if got[1].Call != "JR2*" || got[1].Color != "" {
		t.Errorf("entry1 = %+v", got[1])
	}
}

func TestSanitizeAutoTrackLimit(t *testing.T) {
	var in []AutoTrackEntry
	for i := 0; i < maxAutoTrack+50; i++ {
		in = append(in, AutoTrackEntry{Call: "JA" + string(rune('A'+i%26)) + string(rune('A'+i/26)) + "X"})
	}
	if got := sanitizeAutoTrack(in); len(got) != maxAutoTrack {
		t.Errorf("len = %d, want %d", len(got), maxAutoTrack)
	}
}

func TestNormalizeTrackModes(t *testing.T) {
	c := defaultConfig()
	c.TrackMode, c.FollowMode = "bogus", "bogus"
	c.Normalize()
	if c.TrackMode != "all" || c.FollowMode != "latest" || c.AutoTrack == nil {
		t.Errorf("got %q %q %v", c.TrackMode, c.FollowMode, c.AutoTrack)
	}
}
