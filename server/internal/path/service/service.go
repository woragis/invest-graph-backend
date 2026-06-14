package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	assetrepo "github.com/unipe/invest-graph/backend/server/internal/asset/repository"
	holdingrepo "github.com/unipe/invest-graph/backend/server/internal/holding/repository"
	"github.com/unipe/invest-graph/backend/server/internal/path"
	pathgraph "github.com/unipe/invest-graph/backend/server/internal/path/graph"
	userrepo "github.com/unipe/invest-graph/backend/server/internal/user/repository"
)

type Service struct {
	users    *userrepo.Repository
	holdings *holdingrepo.Repository
	assets   *assetrepo.Repository
}

func New(users *userrepo.Repository, holdings *holdingrepo.Repository, assets *assetrepo.Repository) *Service {
	return &Service{users: users, holdings: holdings, assets: assets}
}

type Request struct {
	Algorithm    string
	TargetTicker string
	TargetAsset  uuid.UUID
	MaxHops      int
	IncludeSteps bool
	MinSim       float64
}

func (s *Service) Find(ctx context.Context, userID uuid.UUID, req Request) (*path.PathResult, error) {
	if _, err := s.users.FindByID(ctx, userID); err != nil {
		return nil, apperrors.NotFound(apperrors.CodePathPostV1ServiceUserNotFound, apperrors.MsgPathPostV1ServiceUserNotFound)
	}

	users, err := s.users.ListAll(ctx)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodePathPostV1ServiceLoadFailed, apperrors.MsgPathPostV1ServiceLoadFailed, err)
	}
	allAssets, _, err := s.assets.List(ctx, "", "", 10000, 0)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodePathPostV1ServiceLoadFailed, apperrors.MsgPathPostV1ServiceLoadFailed, err)
	}

	portfolios := make(map[uuid.UUID]map[string]struct{}, len(users))
	for _, u := range users {
		tickers, err := s.holdings.ListTickersByUserID(ctx, u.ID)
		if err != nil {
			return nil, apperrors.InternalCause(apperrors.CodePathPostV1ServiceLoadFailed, apperrors.MsgPathPostV1ServiceLoadFailed, err)
		}
		set := make(map[string]struct{}, len(tickers))
		for _, t := range tickers {
			set[t] = struct{}{}
		}
		portfolios[u.ID] = set
	}

	g := pathgraph.Build(pathgraph.BuildInput{
		Users: users, Portfolios: portfolios, Assets: allAssets, MinSim: req.MinSim,
	})

	source, ok := g.IndexOf(userID)
	if !ok {
		return nil, apperrors.NotFound(apperrors.CodePathPostV1ServiceUserNotFound, apperrors.MsgPathPostV1ServiceUserNotFound)
	}

	targetAssetID := req.TargetAsset
	if targetAssetID == uuid.Nil {
		ticker := strings.ToUpper(strings.TrimSpace(req.TargetTicker))
		if ticker == "" {
			return nil, apperrors.Invalid(apperrors.CodePathPostV1ServiceTickerEmpty, apperrors.MsgPathPostV1ServiceTickerEmpty)
		}
		a, err := s.assets.FindByTicker(ctx, ticker)
		if err != nil {
			return nil, apperrors.NotFound(apperrors.CodePathPostV1ServiceAssetNotFound, apperrors.MsgPathPostV1ServiceAssetNotFound)
		}
		targetAssetID = a.ID
	}

	target, ok := g.IndexOf(targetAssetID)
	if !ok {
		return nil, apperrors.NotFound(apperrors.CodePathPostV1ServiceAssetNotFound, apperrors.MsgPathPostV1ServiceAssetNotFound)
	}
	if g.Nodes[target].Kind != "asset" {
		return nil, apperrors.Invalid(apperrors.CodePathPostV1ServiceAssetNotFound, apperrors.MsgPathPostV1ServiceAssetNotFound)
	}

	algo := strings.ToLower(strings.TrimSpace(req.Algorithm))
	switch algo {
	case path.AlgoBFS, "":
		return path.RunBFS(g, source, target, req.MaxHops, req.IncludeSteps), nil
	case path.AlgoDFS:
		return path.RunDFS(g, source, target, req.MaxHops, req.IncludeSteps), nil
	case path.AlgoDijkstra:
		return path.RunDijkstra(g, source, target, req.IncludeSteps), nil
	case path.AlgoAStar, "a*":
		return path.RunAStar(g, source, target, req.IncludeSteps), nil
	case path.AlgoGreedy:
		return path.RunGreedy(g, source, target, req.MaxHops, req.IncludeSteps), nil
	default:
		return nil, apperrors.Invalid(apperrors.CodePathPostV1ServiceAlgoInvalid, apperrors.MsgPathPostV1ServiceAlgoInvalid)
	}
}
