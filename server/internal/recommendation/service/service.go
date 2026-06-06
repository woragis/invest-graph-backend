package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"gorm.io/gorm"
)

type UserReader interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	ListAll(ctx context.Context) ([]models.User, error)
}

type HoldingReader interface {
	ListTickersByUserID(ctx context.Context, userID uuid.UUID) ([]string, error)
}

type AssetReader interface {
	FindByTicker(ctx context.Context, ticker string) (*models.Asset, error)
}

type Service struct {
	users    UserReader
	holdings HoldingReader
	assets   AssetReader
	defaultK     int
	defaultLimit int
	minSimilarity float64
}

func New(users UserReader, holdings HoldingReader, assets AssetReader) *Service {
	return &Service{
		users:         users,
		holdings:      holdings,
		assets:        assets,
		defaultK:      envInt("RECOMMENDATION_DEFAULT_K", 4),
		defaultLimit:  envInt("RECOMMENDATION_DEFAULT_LIMIT", 5),
		minSimilarity: envFloat("SIMILARITY_MIN_THRESHOLD", 0),
	}
}

type Params struct {
	K             int
	Limit         int
	MinSimilarity float64
}

type WhyUser struct {
	UserID      uuid.UUID `json:"userId"`
	DisplayName string    `json:"displayName"`
	Similarity  float64   `json:"similarity"`
}

type RecommendationItem struct {
	Rank        int            `json:"rank"`
	Score       float64        `json:"score"`
	Asset       models.Asset   `json:"asset"`
	WhyUsers    []WhyUser      `json:"whyUsers"`
	Explanation string         `json:"explanation"`
}

type Result struct {
	UserID          uuid.UUID            `json:"userId"`
	Params          Params               `json:"params"`
	Recommendations []RecommendationItem `json:"recommendations"`
}

type neighbor struct {
	user models.User
	sim  float64
}

type userPortfolio struct {
	user    models.User
	tickers map[string]struct{}
}

func (s *Service) GetForUser(ctx context.Context, userID uuid.UUID, p Params) (*Result, error) {
	if _, err := s.users.FindByID(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeRecommendationGetV1ServiceUserNotFound, apperrors.MsgRecommendationGetV1ServiceUserNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeRecommendationGetV1ServiceLoadFailed, apperrors.MsgRecommendationGetV1ServiceLoadFailed, err)
	}
	k, limit, minSim := s.normalizeParams(p)
	portfolios, err := s.loadPortfolios(ctx)
	if err != nil {
		return nil, err
	}
	target, ok := portfolios[userID]
	if !ok {
		return nil, apperrors.NotFound(apperrors.CodeRecommendationGetV1ServiceUserNotFound, apperrors.MsgRecommendationGetV1ServiceUserNotFound)
	}

	neighbors := s.topNeighbors(target, portfolios, userID, k, minSim)
	recs, err := s.scoreRecommendations(ctx, target, neighbors, limit)
	if err != nil {
		return nil, err
	}

	return &Result{
		UserID: userID,
		Params: Params{K: k, Limit: limit, MinSimilarity: minSim},
		Recommendations: recs,
	}, nil
}

func (s *Service) normalizeParams(p Params) (k, limit int, minSim float64) {
	k = p.K
	if k <= 0 {
		k = s.defaultK
	}
	limit = p.Limit
	if limit <= 0 {
		limit = s.defaultLimit
	}
	minSim = p.MinSimilarity
	if minSim < 0 {
		minSim = s.minSimilarity
	}
	return k, limit, minSim
}

func (s *Service) loadPortfolios(ctx context.Context) (map[uuid.UUID]userPortfolio, error) {
	users, err := s.users.ListAll(ctx)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeRecommendationGetV1ServiceLoadFailed, apperrors.MsgRecommendationGetV1ServiceLoadFailed, err)
	}
	out := make(map[uuid.UUID]userPortfolio, len(users))
	for _, u := range users {
		tickers, err := s.holdings.ListTickersByUserID(ctx, u.ID)
		if err != nil {
			return nil, apperrors.InternalCause(apperrors.CodeRecommendationGetV1ServiceLoadFailed, apperrors.MsgRecommendationGetV1ServiceLoadFailed, err)
		}
		set := make(map[string]struct{}, len(tickers))
		for _, t := range tickers {
			set[strings.ToUpper(t)] = struct{}{}
		}
		out[u.ID] = userPortfolio{user: u, tickers: set}
	}
	return out, nil
}

func (s *Service) topNeighbors(target userPortfolio, all map[uuid.UUID]userPortfolio, userID uuid.UUID, k int, minSim float64) []neighbor {
	var neighbors []neighbor
	for id, p := range all {
		if id == userID {
			continue
		}
		sim := Jaccard(target.tickers, p.tickers)
		if sim > minSim {
			neighbors = append(neighbors, neighbor{user: p.user, sim: sim})
		}
	}
	sort.Slice(neighbors, func(i, j int) bool { return neighbors[i].sim > neighbors[j].sim })
	if len(neighbors) > k {
		neighbors = neighbors[:k]
	}
	return neighbors
}

func (s *Service) scoreRecommendations(ctx context.Context, target userPortfolio, neighbors []neighbor, limit int) ([]RecommendationItem, error) {
	scores := map[string]float64{}
	why := map[string][]WhyUser{}

	for _, n := range neighbors {
		tickers, err := s.holdings.ListTickersByUserID(ctx, n.user.ID)
		if err != nil {
			return nil, apperrors.InternalCause(apperrors.CodeRecommendationGetV1ServiceLoadFailed, apperrors.MsgRecommendationGetV1ServiceLoadFailed, err)
		}
		for _, t := range tickers {
			key := strings.ToUpper(t)
			if _, owned := target.tickers[key]; owned {
				continue
			}
			scores[key] += n.sim
			why[key] = append(why[key], WhyUser{
				UserID:      n.user.ID,
				DisplayName: n.user.DisplayName,
				Similarity:  n.sim,
			})
		}
	}

	type scored struct {
		ticker string
		score  float64
	}
	var ranked []scored
	for t, sc := range scores {
		ranked = append(ranked, scored{ticker: t, score: sc})
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}

	items := make([]RecommendationItem, 0, len(ranked))
	for i, r := range ranked {
		asset, err := s.assets.FindByTicker(ctx, r.ticker)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return nil, apperrors.InternalCause(apperrors.CodeRecommendationGetV1ServiceLoadFailed, apperrors.MsgRecommendationGetV1ServiceLoadFailed, err)
		}
		score := r.score
		if score > 1 {
			score = 1
		}
		names := firstNames(why[r.ticker])
		items = append(items, RecommendationItem{
			Rank:        i + 1,
			Score:       score,
			Asset:       *asset,
			WhyUsers:    why[r.ticker],
			Explanation: fmt.Sprintf("Usuários similares: %s também têm este ativo.", strings.Join(names, ", ")),
		})
	}
	return items, nil
}

func firstNames(users []WhyUser) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, u := range users {
		name := u.DisplayName
		if i := strings.Index(name, " "); i > 0 {
			name = name[:i]
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	return out
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func envFloat(key string, def float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return n
}
