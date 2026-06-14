package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	explrepo "github.com/unipe/invest-graph/backend/server/internal/explanation/repository"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"github.com/unipe/invest-graph/backend/server/internal/queue"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
	userrepo "github.com/unipe/invest-graph/backend/server/internal/user/repository"
	"gorm.io/gorm"
)

type Service struct {
	jobs  *explrepo.Repository
	users *userrepo.Repository
	recs  *recsvc.Service
	queue *queue.Client
}

func New(jobs *explrepo.Repository, users *userrepo.Repository, recs *recsvc.Service, q *queue.Client) *Service {
	return &Service{jobs: jobs, users: users, recs: recs, queue: q}
}

type InputSnapshot struct {
	User struct {
		DisplayName string   `json:"displayName"`
		Profile     string   `json:"profile"`
		Holdings    []string `json:"holdings"`
	} `json:"user"`
	Recommendation struct {
		Ticker    string  `json:"ticker"`
		Name      string  `json:"name"`
		AssetType string  `json:"assetType"`
		RiskLevel string  `json:"riskLevel"`
		Score     float64 `json:"score"`
		Rank      int     `json:"rank"`
	} `json:"recommendation"`
	WhyUsers                 []recsvc.WhyUser `json:"whyUsers"`
	DeterministicExplanation string           `json:"deterministicExplanation"`
}

type EnqueueResult struct {
	JobID  uuid.UUID `json:"jobId"`
	Status string    `json:"status"`
}

type JobView struct {
	ID            uuid.UUID       `json:"id"`
	UserID        uuid.UUID       `json:"userId"`
	AssetID       uuid.UUID       `json:"assetId"`
	Status        string          `json:"status"`
	InputSnapshot json.RawMessage `json:"inputSnapshot,omitempty"`
	Narrative     *string         `json:"narrative,omitempty"`
	Model         *string         `json:"model,omitempty"`
	TokensUsed    *int            `json:"tokensUsed,omitempty"`
	ErrorMessage  *string         `json:"errorMessage,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	FinishedAt    *time.Time      `json:"finishedAt,omitempty"`
}

func (s *Service) EnqueueExplain(ctx context.Context, userID uuid.UUID, ticker string) (*EnqueueResult, error) {
	if s.queue == nil {
		return nil, apperrors.Unavailable(apperrors.CodeExplanationPostV1ServiceQueueUnavailable, apperrors.MsgExplanationPostV1ServiceQueueUnavailable)
	}
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeExplanationPostV1ServiceUserNotFound, apperrors.MsgExplanationPostV1ServiceUserNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeExplanationPostV1ServiceLoadFailed, apperrors.MsgExplanationPostV1ServiceLoadFailed, err)
	}
	userHoldings, err := s.recs.ListHoldingsTickers(ctx, userID)
	if err != nil {
		return nil, err
	}
	rec, err := s.recs.FindByTicker(ctx, userID, ticker, recsvc.Params{})
	if err != nil {
		return nil, err
	}

	var snap InputSnapshot
	snap.User.DisplayName = user.DisplayName
	snap.User.Profile = user.Profile
	snap.User.Holdings = userHoldings
	snap.Recommendation.Ticker = rec.Asset.Ticker
	snap.Recommendation.Name = rec.Asset.Name
	snap.Recommendation.AssetType = rec.Asset.AssetType
	snap.Recommendation.RiskLevel = rec.Asset.RiskLevel
	snap.Recommendation.Score = rec.Score
	snap.Recommendation.Rank = rec.Rank
	snap.WhyUsers = rec.WhyUsers
	snap.DeterministicExplanation = rec.Explanation

	rawSnap, err := json.Marshal(snap)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeExplanationPostV1ServiceLoadFailed, apperrors.MsgExplanationPostV1ServiceLoadFailed, err)
	}

	job := &models.ExplanationJob{
		UserID:        userID,
		AssetID:       rec.Asset.ID,
		Status:        "pending",
		InputSnapshot: rawSnap,
	}
	if err := s.jobs.Create(ctx, job); err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeExplanationPostV1ServiceLoadFailed, apperrors.MsgExplanationPostV1ServiceLoadFailed, err)
	}
	if err := s.queue.EnqueueRecommendationExplain(ctx, job.ID.String()); err != nil {
		_ = s.jobs.MarkFailed(ctx, job.ID, err.Error())
		return nil, apperrors.InternalCause(apperrors.CodeExplanationPostV1ServiceLoadFailed, apperrors.MsgExplanationPostV1ServiceLoadFailed, err)
	}
	return &EnqueueResult{JobID: job.ID, Status: job.Status}, nil
}

func (s *Service) GetJob(ctx context.Context, jobID uuid.UUID) (*JobView, error) {
	job, err := s.jobs.FindByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeExplanationGetV1ServiceNotFound, apperrors.MsgExplanationGetV1ServiceNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeExplanationGetV1ServiceLoadFailed, apperrors.MsgExplanationGetV1ServiceLoadFailed, err)
	}
	return toJobView(job), nil
}

func toJobView(job *models.ExplanationJob) *JobView {
	return &JobView{
		ID: job.ID, UserID: job.UserID, AssetID: job.AssetID, Status: job.Status,
		InputSnapshot: job.InputSnapshot, Narrative: job.Narrative, Model: job.Model,
		TokensUsed: job.TokensUsed, ErrorMessage: job.ErrorMessage,
		CreatedAt: job.CreatedAt, FinishedAt: job.FinishedAt,
	}
}
