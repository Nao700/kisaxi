package main

import "testing"

func TestMsgStoreDelete(t *testing.T) {
	s := NewMsgStore()
	a := s.NewOutgoing("JR2TTA", "JA1ABC-0", "a")
	s.Incoming(&Packet{Src: "JA1ABC", MsgTo: "JR2TTA", MsgID: "1", MsgText: "b"}, "RF")
	c := s.NewOutgoing("JR2TTA", "JA2XYZ", "c")
	if got := s.Delete([]int64{a.ID}, ""); len(got) != 1 || len(s.All()) != 2 {
		t.Fatalf("個別削除に失敗: %v", got)
	}
	if got := s.Delete(nil, "ja1abc"); len(got) != 1 {
		t.Fatalf("局ごとの削除に失敗: %v", got)
	}
	if l := s.All(); len(l) != 1 || l[0].ID != c.ID {
		t.Fatalf("他局のメッセージが消えた: %v", l)
	}
}
