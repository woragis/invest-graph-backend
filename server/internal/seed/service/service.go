package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"gorm.io/gorm"
)

type Result struct {
	UsersCreated    int `json:"usersCreated"`
	AssetsCreated   int `json:"assetsCreated"`
	HoldingsCreated int `json:"holdingsCreated"`
}

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

var demoAssets = []models.Asset{
	{Ticker: "PETR4", Name: "Petrobras (PETR4)", AssetType: "acao", Sector: "energia", RiskLevel: "alto", YieldLabel: "12%"},
	{Ticker: "VALE3", Name: "Vale (VALE3)", AssetType: "acao", Sector: "mineração", RiskLevel: "alto", YieldLabel: "9%"},
	{Ticker: "ITUB4", Name: "Itaú (ITUB4)", AssetType: "acao", Sector: "financeiro", RiskLevel: "médio", YieldLabel: "6%"},
	{Ticker: "XPML11", Name: "XPML11 FII", AssetType: "fii", Sector: "shopping", RiskLevel: "médio", YieldLabel: "10%"},
	{Ticker: "KNRI11", Name: "KNRI11 FII", AssetType: "fii", Sector: "logística", RiskLevel: "médio", YieldLabel: "9%"},
	{Ticker: "TESOURO", Name: "Tesouro IPCA+", AssetType: "renda_fixa", Sector: "gov", RiskLevel: "baixo", YieldLabel: "7%"},
	{Ticker: "CDB", Name: "CDB 120% CDI", AssetType: "renda_fixa", Sector: "banco", RiskLevel: "baixo", YieldLabel: "11%"},
	{Ticker: "BOVA11", Name: "BOVA11 ETF", AssetType: "etf", Sector: "ibovespa", RiskLevel: "alto", YieldLabel: "var"},
	{Ticker: "IVVB11", Name: "IVVB11 S&P500", AssetType: "etf", Sector: "exterior", RiskLevel: "médio", YieldLabel: "var"},
	{Ticker: "BTLG11", Name: "BTLG11 FII", AssetType: "fii", Sector: "logística", RiskLevel: "médio", YieldLabel: "8%"},
}

type demoUser struct {
	Name    string
	Profile string
	Color   string
	Holdings []string
}

var demoUsers = []demoUser{
	{Name: "Ana Lima", Profile: "conservador", Color: "#7F77DD", Holdings: []string{"TESOURO", "CDB", "KNRI11"}},
	{Name: "Bruno Melo", Profile: "moderado", Color: "#1D9E75", Holdings: []string{"ITUB4", "XPML11", "TESOURO", "CDB"}},
	{Name: "Carla Souza", Profile: "arrojado", Color: "#D85A30", Holdings: []string{"PETR4", "VALE3", "BOVA11"}},
	{Name: "Diego Nunes", Profile: "moderado", Color: "#BA7517", Holdings: []string{"ITUB4", "KNRI11", "IVVB11"}},
	{Name: "Elena Castro", Profile: "conservador", Color: "#7F77DD", Holdings: []string{"TESOURO", "CDB", "BTLG11"}},
	{Name: "Felipe Ramos", Profile: "arrojado", Color: "#D85A30", Holdings: []string{"VALE3", "BOVA11", "IVVB11"}},
	{Name: "Gabi Ferreira", Profile: "moderado", Color: "#1D9E75", Holdings: []string{"XPML11", "BTLG11", "ITUB4"}},
	{Name: "Hugo Alves", Profile: "arrojado", Color: "#D85A30", Holdings: []string{"PETR4", "BOVA11", "IVVB11", "VALE3"}},
	{Name: "Iris Pinto", Profile: "conservador", Color: "#7F77DD", Holdings: []string{"TESOURO", "CDB", "XPML11"}},
	{Name: "João Dias", Profile: "moderado", Color: "#1D9E75", Holdings: []string{"KNRI11", "BTLG11", "IVVB11"}},
}

func (s *Service) SeedDemo(ctx context.Context) (*Result, error) {
	var res Result
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM holdings").Error; err != nil {
			return fmt.Errorf("clear holdings: %w", err)
		}
		if err := tx.Exec("DELETE FROM users").Error; err != nil {
			return fmt.Errorf("clear users: %w", err)
		}
		if err := tx.Exec("DELETE FROM assets").Error; err != nil {
			return fmt.Errorf("clear assets: %w", err)
		}

		tickerToID := make(map[string]uuid.UUID, len(demoAssets))
		for _, a := range demoAssets {
			row := a
			row.ID = uuid.New()
			if err := tx.Create(&row).Error; err != nil {
				return fmt.Errorf("create asset %s: %w", row.Ticker, err)
			}
			tickerToID[row.Ticker] = row.ID
			res.AssetsCreated++
		}

		for _, du := range demoUsers {
			u := models.User{
				ID:          uuid.New(),
				DisplayName: du.Name,
				Profile:     du.Profile,
				AvatarColor: du.Color,
			}
			parts := strings.Fields(du.Name)
			if len(parts) >= 2 {
				u.Initials = strings.ToUpper(string(parts[0][0]) + string(parts[len(parts)-1][0]))
			}
			if err := tx.Create(&u).Error; err != nil {
				return fmt.Errorf("create user %s: %w", du.Name, err)
			}
			res.UsersCreated++
			for _, ticker := range du.Holdings {
				aid, ok := tickerToID[ticker]
				if !ok {
					return fmt.Errorf("unknown ticker %s for user %s", ticker, du.Name)
				}
				h := models.Holding{UserID: u.ID, AssetID: aid}
				if err := tx.Create(&h).Error; err != nil {
					return fmt.Errorf("create holding: %w", err)
				}
				res.HoldingsCreated++
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}
