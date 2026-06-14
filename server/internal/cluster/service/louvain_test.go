package service

import "testing"

func TestLouvainThreeCliques(t *testing.T) {
	// 3 cliques of 3 nodes each, fully connected within clique
	n := 9
	var edges []weightedEdge
	for g := 0; g < 3; g++ {
		base := g * 3
		for i := base; i < base+3; i++ {
			for j := i + 1; j < base+3; j++ {
				edges = append(edges, weightedEdge{i: i, j: j, w: 0.8})
			}
		}
	}
	comm, _ := louvain(n, edges)
	// each clique should share one community id
	for g := 0; g < 3; g++ {
		base := g * 3
		c0 := comm[base]
		if comm[base+1] != c0 || comm[base+2] != c0 {
			t.Fatalf("clique %d not merged: %v", g, comm[base:base+3])
		}
	}
	seen := map[int]struct{}{}
	for _, c := range comm {
		seen[c] = struct{}{}
	}
	if len(seen) != 3 {
		t.Fatalf("expected 3 communities, got %d (%v)", len(seen), comm)
	}
}

func TestLouvainIsolatedNodes(t *testing.T) {
	comm, q := louvain(3, nil)
	if len(comm) != 3 {
		t.Fatalf("expected 3 assignments, got %v", comm)
	}
	if q != 0 {
		t.Fatalf("expected zero modularity for empty graph, got %v", q)
	}
}
