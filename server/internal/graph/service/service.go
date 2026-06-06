package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	assetrepo "github.com/unipe/invest-graph/backend/server/internal/asset/repository"
	holdingrepo "github.com/unipe/invest-graph/backend/server/internal/holding/repository"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	userrepo "github.com/unipe/invest-graph/backend/server/internal/user/repository"
	"gorm.io/gorm"
)

type Service struct {
	users    *userrepo.Repository
	holdings *holdingrepo.Repository
	assets   *assetrepo.Repository
	recs     *recsvc.Service
}

func New(users *userrepo.Repository, holdings *holdingrepo.Repository, assets *assetrepo.Repository, recs *recsvc.Service) *Service {
	return &Service{users: users, holdings: holdings, assets: assets, recs: recs}
}

type Options struct {
	SelectedUserID       *uuid.UUID
	IncludeAssets        bool
	IncludeSimilarity    bool
	SimilarityMin        float64
}

type Node struct {
	ID          uuid.UUID      `json:"id"`
	Kind        string         `json:"kind"`
	Label       string         `json:"label"`
	Initials    string         `json:"initials,omitempty"`
	Profile     string         `json:"profile,omitempty"`
	AvatarColor string         `json:"avatarColor,omitempty"`
	Ticker      string         `json:"ticker,omitempty"`
	AssetType   string         `json:"assetType,omitempty"`
	RiskLevel   string         `json:"riskLevel,omitempty"`
	Meta        map[string]any `json:"meta,omitempty"`
}

type Edge struct {
	Kind   string    `json:"kind"`
	From   uuid.UUID `json:"from"`
	To     uuid.UUID `json:"to"`
	Weight float64   `json:"weight,omitempty"`
}

type Highlight struct {
	SelectedUserID      *uuid.UUID  `json:"selectedUserId,omitempty"`
	NeighborUserIDs     []uuid.UUID `json:"neighborUserIds,omitempty"`
	RecommendedAssetIDs []uuid.UUID `json:"recommendedAssetIds,omitempty"`
	OwnedAssetIDs       []uuid.UUID `json:"ownedAssetIds,omitempty"`
}

type Stats struct {
	UserCount            int `json:"userCount"`
	AssetCount           int `json:"assetCount"`
	OwnershipEdgeCount   int `json:"ownershipEdgeCount"`
	SimilarityEdgeCount  int `json:"similarityEdgeCount"`
}

type Result struct {
	Nodes     []Node     `json:"nodes"`
	Edges     []Edge     `json:"edges"`
	Highlight *Highlight `json:"highlight,omitempty"`
	Stats     Stats      `json:"stats"`
}

func (s *Service) Build(ctx context.Context, opt Options) (*Result, error) {
	users, err := s.users.ListAll(ctx)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeGraphGetV1ServiceLoadFailed, apperrors.MsgGraphGetV1ServiceLoadFailed, err)
	}
	assets, _, err := s.assets.List(ctx, "", "", 10000, 0)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeGraphGetV1ServiceLoadFailed, apperrors.MsgGraphGetV1ServiceLoadFailed, err)
	}

	portfolios := make(map[uuid.UUID]map[string]struct{}, len(users))
	for _, u := range users {
		tickers, err := s.holdings.ListTickersByUserID(ctx, u.ID)
		if err != nil {
			return nil, apperrors.InternalCause(apperrors.CodeGraphGetV1ServiceLoadFailed, apperrors.MsgGraphGetV1ServiceLoadFailed, err)
		}
		set := make(map[string]struct{}, len(tickers))
		for _, t := range tickers {
			set[t] = struct{}{}
		}
		portfolios[u.ID] = set
	}

	tickerToAsset := make(map[string]models.Asset, len(assets))
	for _, a := range assets {
		tickerToAsset[a.Ticker] = a
	}

	var nodes []Node
	for _, u := range users {
		nodes = append(nodes, Node{
			ID: u.ID, Kind: "user", Label: u.DisplayName,
			Initials: u.Initials, Profile: u.Profile, AvatarColor: u.AvatarColor,
			Meta: map[string]any{"holdingCount": len(portfolios[u.ID])},
		})
	}
	if opt.IncludeAssets {
		for _, a := range assets {
			nodes = append(nodes, Node{
				ID: a.ID, Kind: "asset", Label: a.Ticker, Ticker: a.Ticker,
				AssetType: a.AssetType, RiskLevel: a.RiskLevel,
			})
		}
	}

	var edges []Edge
	ownershipCount := 0
	for _, u := range users {
		for ticker := range portfolios[u.ID] {
			a, ok := tickerToAsset[ticker]
			if !ok {
				continue
			}
			edges = append(edges, Edge{Kind: "owns", From: u.ID, To: a.ID})
			ownershipCount++
		}
	}

	simCount := 0
	if opt.IncludeSimilarity {
		for i := 0; i < len(users); i++ {
			for j := i + 1; j < len(users); j++ {
				sim := recsvc.Jaccard(portfolios[users[i].ID], portfolios[users[j].ID])
				if sim > opt.SimilarityMin {
					edges = append(edges, Edge{
						Kind: "sim", From: users[i].ID, To: users[j].ID, Weight: sim,
					})
					simCount++
				}
			}
		}
	}

	var highlight *Highlight
	if opt.SelectedUserID != nil {
		hl, err := s.buildHighlight(ctx, *opt.SelectedUserID, portfolios, tickerToAsset)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			if ae, ok := apperrors.As(err); ok {
				return nil, ae
			}
		} else if err == nil {
			highlight = hl
		}
	}

	return &Result{
		Nodes:     nodes,
		Edges:     edges,
		Highlight: highlight,
		Stats: Stats{
			UserCount:           len(users),
			AssetCount:          len(assets),
			OwnershipEdgeCount:  ownershipCount,
			SimilarityEdgeCount: simCount,
		},
	}, nil
}

func (s *Service) buildHighlight(ctx context.Context, userID uuid.UUID, portfolios map[uuid.UUID]map[string]struct{}, tickerToAsset map[string]models.Asset) (*Highlight, error) {
	target := portfolios[userID]
	if target == nil {
		if _, err := s.users.FindByID(ctx, userID); err != nil {
			return nil, err
		}
		target = map[string]struct{}{}
	}

	var neighborIDs []uuid.UUID
	for id, p := range portfolios {
		if id == userID {
			continue
		}
		if recsvc.Jaccard(target, p) > 0 {
			neighborIDs = append(neighborIDs, id)
		}
	}

	var owned []uuid.UUID
	for t := range target {
		if a, ok := tickerToAsset[t]; ok {
			owned = append(owned, a.ID)
		}
	}

	var recAssetIDs []uuid.UUID
	recResult, err := s.recs.GetForUser(ctx, userID, recsvc.Params{})
	if err == nil {
		for _, r := range recResult.Recommendations {
			recAssetIDs = append(recAssetIDs, r.Asset.ID)
		}
	}

	return &Highlight{
		SelectedUserID:      &userID,
		NeighborUserIDs:     neighborIDs,
		RecommendedAssetIDs: recAssetIDs,
		OwnedAssetIDs:       owned,
	}, nil
}
