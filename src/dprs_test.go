package main

import (
	"strings"
	"testing"
	"time"
)

func TestIsDPRS(t *testing.T) {
	cases := map[string]bool{
		"JA1ABC>APDPRS,DSTAR*,qAR,JA1RL:!3540.00N/13946.00E>": true,
		"JA1ABC>APDG03,TCPIP*:!3540.00N/13946.00E>":           true,
		"JA1ABC>API510,DSTAR*:!3540.00N/13946.00E>":           true,
		"JA1ABC>APD5T1:!3540.00N/13946.00E>":                  true,
		"JA1ABC>APJID2:!3540.00N/13946.00E>":                  true,
		"JA1ABC>AP123D:!3540.00N/13946.00E>":                  true,
		"JA1ABC>APRS,WIDE1-1:!3540.00ND13946.00E&":            false, // オーバーレイ D の別機器
		"JA1ABC>APY02D,WIDE1-1:!3540.00N/13946.00E>":          false,
		"JA1ABC>APDW17,WIDE1-1:!3540.00N/13946.00E>":          false, // DireWolf
	}
	for line, want := range cases {
		p, err := ParseTNC2(line)
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		if got := isDPRS(p); got != want {
			t.Errorf("%s: got %v want %v", line, got, want)
		}
	}
	p, _ := ParseTNC2("JA1ABC>APDPRS:!3540.00N/13946.00E>")
	if !ignoredPacket(Config{NoDPRS: true}, p) || ignoredPacket(Config{}, p) {
		t.Error("NoDPRS の切り替えが効いていない")
	}
}

func TestPurgeDPRS(t *testing.T) {
	a := NewApp(Config{NoDPRS: true}, t.TempDir()+"/c.json", t.TempDir())
	now := time.Now()
	for _, line := range []string{
		"JA1ABC>APDPRS,DSTAR*:!3540.00N/13946.00E>",
		"JA1XYZ>APRS,WIDE1-1:!3540.00N/13946.00E>",
	} {
		p, _ := ParseTNC2(line)
		a.db.Update(p, "IS", now, 10)
		a.recent.Add(PacketEvent{T: now.UnixMilli(), Dir: "IS", Raw: line})
	}
	a.purgeDPRS()
	st := a.db.All()
	if len(st) != 1 || st[0].Call != "JA1XYZ" {
		t.Fatalf("stations after purge: %+v", st)
	}
	if pk := a.recent.All(); len(pk) != 1 || !strings.HasPrefix(pk[0].Raw, "JA1XYZ") {
		t.Fatalf("packets after purge: %+v", pk)
	}
	a.emitPacket("RF", "JA1ABC>APDG03:!3540.00N/13946.00E>")
	if len(a.recent.All()) != 1 {
		t.Error("NoDPRS でもパケット欄に DPRS が出ている")
	}
}

func TestIsDPRSAPI152IS(t *testing.T) {
	line := "7M2IBO>API152,DSTAR*,qAS,JP1YIU-IS:!3537.85N/13947.98E[/"
	p, err := ParseTNC2(line)
	if err != nil || !isDPRS(p) || !rawIsDPRS(line) {
		t.Fatalf("not detected: %v", err)
	}
}

// 受信経路 (IS / RF / サードパーティ) のどれでも、除外設定がオンなら局が一覧に入らない。
func TestNoDPRSReceivePaths(t *testing.T) {
	a := NewApp(Config{NoDPRS: true}, t.TempDir()+"/c.json", t.TempDir())
	a.onISLine("7M2IBO>API152,DSTAR*,qAS,JP1YIU-IS:!3537.85N/13947.98E[/")
	a.handleRF("7M2IBO>API152,DSTAR*:!3537.85N/13947.98E[/")
	a.handleRF("JA1RL>APRS,WIDE1-1:}7M2IBO>API152,TCPIP,JA1RL*:!3537.85N/13947.98E[/")
	a.onISLine("JA1RL-1>APRS,TCPIP*,qAR,JA1RL:}7M2IBO>API152,TCPIP,JA1RL*:!3537.85N/13947.98E[/")
	if st := a.db.All(); len(st) != 0 {
		t.Fatalf("DPRS の局が一覧に入った: %+v", st)
	}
	if pk := a.recent.All(); len(pk) != 0 {
		t.Fatalf("DPRS のパケットがパケット欄に出た: %+v", pk)
	}
}
