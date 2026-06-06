package service

import "testing"

func TestJaccard_PrototypeExample(t *testing.T) {
	ana := map[string]struct{}{"TESOURO": {}, "CDB": {}, "KNRI11": {}}
	carlos := map[string]struct{}{"TESOURO": {}, "CDB": {}, "BOVA11": {}}
	got := Jaccard(ana, carlos)
	want := 0.5
	if got != want {
		t.Fatalf("Jaccard(ana, carlos) = %v, want %v", got, want)
	}
}

func TestJaccard_NoOverlap(t *testing.T) {
	a := map[string]struct{}{"PETR4": {}}
	b := map[string]struct{}{"TESOURO": {}}
	if got := Jaccard(a, b); got != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
}
