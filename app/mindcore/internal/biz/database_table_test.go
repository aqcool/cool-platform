package biz

import (
	"testing"
)

func TestMergeDatabaseRecords(t *testing.T) {
	existing := []*DatabaseRecord{{ID: "a", Values: map[string]string{"x": "1"}}}
	add := []*DatabaseRecord{{ID: "b", Values: map[string]string{"y": "2"}}}
	alter := []*DatabaseRecord{{ID: "a", Values: map[string]string{"x": "9"}}}
	del := []*DatabaseRecord{{ID: "c"}}
	merged := MergeDatabaseRecords(existing, add, alter, del)
	if len(merged) != 2 {
		t.Fatalf("expected 2 records, got %d", len(merged))
	}
	byID := map[string]*DatabaseRecord{}
	for _, r := range merged {
		byID[r.ID] = r
	}
	if byID["a"].Values["x"] != "9" {
		t.Fatalf("alter failed: %+v", byID["a"])
	}
	if byID["b"] == nil {
		t.Fatal("missing added record")
	}
}

func TestEmbedExtractOnlineRecords(t *testing.T) {
	records := []*DatabaseRecord{{ID: "r1", Values: map[string]string{"k": "v"}}}
	cfg := EmbedOnlineRecords(`{"foo":1}`, records)
	out := ExtractOnlineRecords(cfg)
	if len(out) != 1 || out[0].ID != "r1" {
		t.Fatalf("round trip failed: %+v", out)
	}
}
