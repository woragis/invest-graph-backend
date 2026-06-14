package graph

import (
	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
)

const (
	KindSim  = "sim"
	KindOwns = "owns"
)

type Edge struct {
	To     int
	Kind   string
	Weight float64
	Sim    float64
}

type Node struct {
	ID     uuid.UUID
	Kind   string
	Label  string
	Ticker string
}

type Graph struct {
	Nodes       []Node
	idIndex     map[uuid.UUID]int
	Adj         [][]Edge
	TargetAsset int
}

type BuildInput struct {
	Users      []models.User
	Portfolios map[uuid.UUID]map[string]struct{}
	Assets     []models.Asset
	MinSim     float64
}

func Build(in BuildInput) *Graph {
	tickerToAsset := make(map[string]models.Asset, len(in.Assets))
	for _, a := range in.Assets {
		tickerToAsset[a.Ticker] = a
	}

	g := &Graph{
		Nodes:   make([]Node, 0, len(in.Users)+len(in.Assets)),
		idIndex: make(map[uuid.UUID]int, len(in.Users)+len(in.Assets)),
	}
	for _, u := range in.Users {
		g.addNode(Node{ID: u.ID, Kind: "user", Label: u.DisplayName})
	}
	for _, a := range in.Assets {
		g.addNode(Node{ID: a.ID, Kind: "asset", Label: a.Ticker, Ticker: a.Ticker})
	}

	for _, u := range in.Users {
		from, ok := g.idIndex[u.ID]
		if !ok {
			continue
		}
		for ticker := range in.Portfolios[u.ID] {
			a, ok := tickerToAsset[ticker]
			if !ok {
				continue
			}
			to, ok := g.idIndex[a.ID]
			if !ok {
				continue
			}
			g.Adj[from] = append(g.Adj[from], Edge{To: to, Kind: KindOwns, Weight: 0.05, Sim: 0})
		}
	}

	for i := 0; i < len(in.Users); i++ {
		for j := i + 1; j < len(in.Users); j++ {
			sim := recsvc.Jaccard(in.Portfolios[in.Users[i].ID], in.Portfolios[in.Users[j].ID])
			if sim <= in.MinSim {
				continue
			}
			w := 1 - sim
			a, b := g.idIndex[in.Users[i].ID], g.idIndex[in.Users[j].ID]
			g.Adj[a] = append(g.Adj[a], Edge{To: b, Kind: KindSim, Weight: w, Sim: sim})
			g.Adj[b] = append(g.Adj[b], Edge{To: a, Kind: KindSim, Weight: w, Sim: sim})
		}
	}
	return g
}

func (g *Graph) addNode(n Node) {
	g.idIndex[n.ID] = len(g.Nodes)
	g.Nodes = append(g.Nodes, n)
	g.Adj = append(g.Adj, nil)
}

func (g *Graph) IndexOf(id uuid.UUID) (int, bool) {
	i, ok := g.idIndex[id]
	return i, ok
}

func (g *Graph) SetTargetAsset(id uuid.UUID) {
	if i, ok := g.idIndex[id]; ok {
		g.TargetAsset = i
	}
}

func (g *Graph) UserOwnsAsset(userIdx, assetIdx int) bool {
	if userIdx < 0 || assetIdx < 0 {
		return false
	}
	for _, e := range g.Adj[userIdx] {
		if e.To == assetIdx && e.Kind == KindOwns {
			return true
		}
	}
	return false
}
