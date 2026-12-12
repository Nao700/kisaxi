package main

import (
	"testing"
	"time"
)

func TestTrackPathAlignsWithTrack(t *testing.T) {
	db := NewStationDB()
	now := time.Now()
	mk := func(raw string) *Packet {
		p, err := ParseTNC2(raw)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	db.Update(mk("JA1AAA>APRS,JA1DIG*,WIDE2-1:!3540.00N/13946.00E>"), "RF", now, 3)
	db.Update(mk("JA1AAA>APRS,JA1DIG*,WIDE2-1:!3541.00N/13946.00E>"), "RF", now, 3)
	db.Update(mk("JA1AAA>APRS,TCPIP*:!3542.00N/13946.00E>"), "IS", now, 3)
	s := db.Update(mk("JA1AAA>APRS:!3543.00N/13946.00E>"), "RF", now, 3)
	if len(s.Track) != 3 || len(s.TrackPath) != 3 {
		t.Fatalf("track=%d path=%d", len(s.Track), len(s.TrackPath))
	}
	if s.TrackPath[0] != "RF,JA1DIG*,WIDE2-1" || s.TrackPath[1] != "IS,TCPIP*" || s.TrackPath[2] != "RF" {
		t.Fatalf("%q", s.TrackPath)
	}
}

func TestGarbledPositionJumpIsHeldBack(t *testing.T) {
	db := NewStationDB()
	now := time.Now()
	mk := func(raw string) *Packet {
		p, err := ParseTNC2(raw)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	db.Update(mk("JR2TTA-10>APRS:!3500.00N/13600.00E>"), "RF", now, 10)
	// 緯度は正しいが経度だけ化けた (136E -> 103E) 位置は採用しない
	s := db.Update(mk("JR2TTA-10>APRS:!3500.00N/10300.00E>"), "RF", now.Add(30*time.Second), 10)
	if s.Lon != 136 || len(s.Track) != 0 {
		t.Fatalf("lon=%v track=%d", s.Lon, len(s.Track))
	}
	s = db.Update(mk("JR2TTA-10>APRS:!3501.00N/13601.00E>"), "RF", now.Add(60*time.Second), 10)
	if len(s.Track) != 2 || s.Track[1][1] < 135 {
		t.Fatalf("track=%v", s.Track)
	}
	// 同じ遠方の位置が 2 回続けば本当の移動として採用する
	db.Update(mk("JR2TTA-10>APRS:!3500.00N/10300.00E>"), "RF", now.Add(90*time.Second), 10)
	s = db.Update(mk("JR2TTA-10>APRS:!3500.00N/10300.00E>"), "RF", now.Add(120*time.Second), 10)
	if s.Lon > 104 {
		t.Fatalf("lon=%v", s.Lon)
	}
}

func TestDropTrackSpikes(t *testing.T) {
	tr := []TrackPoint{{35, 136, 1}, {35, 103, 2}, {35.1, 136.1, 3}}
	got, path := dropTrackSpikes(tr, []string{"a", "b", "c"})
	if len(got) != 2 || len(path) != 2 || path[1] != "c" {
		t.Fatalf("%v %v", got, path)
	}
}

func TestSmallGarbledJumpIsHeldBack(t *testing.T) {
	db := NewStationDB()
	now := time.Now()
	mk := func(raw string) *Packet {
		p, err := ParseTNC2(raw)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	db.Update(mk("JF3DTW-9>APRS:!3452.77N/13634.42E>"), "RF", now, 10)
	// 6 分で約 83km (時速 800km 超) 北東へ飛んだ位置は採用しない
	s := db.Update(mk("JF3DTW-9>APRS:!3507.47N/13542.76E>"), "RF", now.Add(6*time.Minute), 10)
	if s.Lat > 35 || len(s.Track) != 0 {
		t.Fatalf("lat=%v track=%d", s.Lat, len(s.Track))
	}
	// 次は元の場所の近く: 保留した位置とは繋がらないので通常どおり採用される
	s = db.Update(mk("JF3DTW-9>APRS:!3452.63N/13634.44E>"), "RF", now.Add(7*time.Minute), 10)
	if len(s.Track) != 2 || s.Track[1][0] > 35 {
		t.Fatalf("track=%v", s.Track)
	}
	// 航空機のように本当に速く動く局は、続けて届く位置から追従できる
	db.Update(mk("JA9AIR>APRS:!3500.00N/13500.00E>"), "RF", now, 10)
	db.Update(mk("JA9AIR>APRS:!3500.00N/13520.00E>"), "RF", now.Add(2*time.Minute), 10)
	s = db.Update(mk("JA9AIR>APRS:!3500.00N/13540.00E>"), "RF", now.Add(4*time.Minute), 10)
	if s.Lon < 135.6 {
		t.Fatalf("lon=%v", s.Lon)
	}
}
