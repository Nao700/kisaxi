package main

import "strings"

// DPRS (D-STAR の位置情報) 由来のパケットかどうかを、宛先 (tocall) で判定する。
// シンボルのオーバーレイ「D」では判定しない (D 以外の局を巻き込まない・D 付きの別の局を巻き込まないため)。
//
//	APDPRS  D-Star (DPRS) ゲートウェイ
//	APDG??  ircDDB Gateway / DStarGateway
//	APD5T?  Open Source DStarGateway
//	APJID2  D-Star ゲートウェイ
//	APnnnD  uSmartDigi D-Gate (nnn は数字)
//	API???  Icom の D-STAR 機 (ID-51 など)
func isDPRS(p *Packet) bool {
	d := strings.ToUpper(p.Dst)
	if i := strings.IndexByte(d, '-'); i >= 0 {
		d = d[:i]
	}
	switch {
	case d == "APDPRS", d == "APJID2":
		return true
	case len(d) == 6 && (strings.HasPrefix(d, "APDG") || strings.HasPrefix(d, "APD5T") || strings.HasPrefix(d, "API")):
		return true
	case len(d) == 6 && strings.HasPrefix(d, "AP") && d[5] == 'D' && isDigits(d[2:5]):
		return true
	}
	return false
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// NoDPRS (config) がオンのとき、D-PRS の局は受信処理・局一覧・地図・パケット欄・ログのいずれにも出さない。
// 表示の扱いを変えたいときは ignoredPacket / emitPacket / purgeDPRS の条件を見直す (NoDPRS をオフにすれば従来どおり全部表示)。
//
// ignoredPacket は除外局の指定、または DPRS 除外の設定により、受信を完全に無視するパケットか。
func ignoredPacket(cfg Config, p *Packet) bool {
	return noRF(cfg.NoRFCalls, p.Src) || (cfg.NoDPRS && isDPRS(p))
}

// rawIsDPRS は TNC2 形式の 1 行 (パケット欄の表示用テキストなど) が DPRS 由来かを判定する。
// サードパーティ形式 ({ で包まれたもの) は中身で判定する。
func rawIsDPRS(line string) bool {
	p, err := ParseTNC2(line)
	if err != nil {
		return false
	}
	if p.Type == "thirdparty" && len(p.Info) > 1 {
		if ip, err := ParseTNC2(p.Info[1:]); err == nil {
			return isDPRS(ip)
		}
	}
	return isDPRS(p)
}

// purgeDPRS は、すでに溜まっている DPRS 由来の局・パケットを一覧・地図・パケット欄から取り除く。
// 除外設定をオンにしたとき、およびオンのまま起動したときに呼ぶ (局が持つ最新の生パケットの宛先で判定する)。
func (a *App) purgeDPRS() {
	for _, k := range a.db.RemoveIf(func(s *Station) bool { return rawIsDPRS(s.Raw) }) {
		a.hub.Broadcast("remove", k)
	}
	a.recent.RemoveIf(func(e PacketEvent) bool { return rawIsDPRS(e.Raw) })
}
