package service

import "math"

type weightedEdge struct {
	i, j int
	w    float64
}

// louvain detects communities via weighted label propagation (Louvain phase-1 style)
// followed by modularity scoring. Suitable for small user–user graphs G₂.
func louvain(n int, edges []weightedEdge) ([]int, float64) {
	if n == 0 {
		return nil, 0
	}
	if n == 1 {
		return []int{0}, 0
	}

	comm := make([]int, n)
	for i := range comm {
		comm[i] = i
	}

	adj := make([]map[int]float64, n)
	degree := make([]float64, n)
	var totalWeight float64

	for _, e := range edges {
		if e.w <= 0 {
			continue
		}
		if adj[e.i] == nil {
			adj[e.i] = make(map[int]float64)
		}
		if adj[e.j] == nil {
			adj[e.j] = make(map[int]float64)
		}
		adj[e.i][e.j] += e.w
		adj[e.j][e.i] += e.w
		degree[e.i] += e.w
		degree[e.j] += e.w
		totalWeight += e.w
	}

	if totalWeight == 0 {
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out, 0
	}

	for iter := 0; iter < 4*n; iter++ {
		changed := false
		for i := 0; i < n; i++ {
			if len(adj[i]) == 0 {
				continue
			}
			weightByComm := make(map[int]float64)
			for nb, w := range adj[i] {
				weightByComm[comm[nb]] += w
			}
			best := comm[i]
			bestW := -1.0
			for c, w := range weightByComm {
				if w > bestW {
					bestW = w
					best = c
				}
			}
			if best != comm[i] {
				comm[i] = best
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	return renumber(comm), modularityQ(n, edges, comm, degree, totalWeight)
}

func modularityQ(_ int, edges []weightedEdge, comm []int, degree []float64, m float64) float64 {
	if m == 0 {
		return 0
	}
	var internal float64
	for _, e := range edges {
		if comm[e.i] == comm[e.j] {
			internal += e.w
		}
	}
	commStrength := make(map[int]float64)
	for i, c := range comm {
		commStrength[c] += degree[i]
	}
	q := internal / m
	for _, s := range commStrength {
		q -= (s * s) / (4 * m * m)
	}
	return q
}

func profileAgreement(profiles []string, comm []int, dominant map[int]string) float64 {
	if len(profiles) == 0 {
		return 0
	}
	var match int
	for i, p := range profiles {
		if dominant[comm[i]] == p {
			match++
		}
	}
	return float64(match) / float64(len(profiles))
}

func roundModularity(q float64) float64 {
	return math.Round(q*1000) / 1000
}

func renumber(comm []int) []int {
	mapOld := make(map[int]int)
	next := 0
	out := make([]int, len(comm))
	for i, c := range comm {
		if _, ok := mapOld[c]; !ok {
			mapOld[c] = next
			next++
		}
		out[i] = mapOld[c]
	}
	return out
}
