package httpserver

import (
	assetsvc "github.com/unipe/invest-graph/backend/server/internal/asset/service"
	clustersvc "github.com/unipe/invest-graph/backend/server/internal/cluster/service"
	explsvc "github.com/unipe/invest-graph/backend/server/internal/explanation/service"
	graphsvc "github.com/unipe/invest-graph/backend/server/internal/graph/service"
	holdingsvc "github.com/unipe/invest-graph/backend/server/internal/holding/service"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
	pathsvc "github.com/unipe/invest-graph/backend/server/internal/path/service"
	seedsvc "github.com/unipe/invest-graph/backend/server/internal/seed/service"
	simsvc "github.com/unipe/invest-graph/backend/server/internal/similarity/service"
	usersvc "github.com/unipe/invest-graph/backend/server/internal/user/service"
	redisc "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// App wires shared infrastructure and domain services for HTTP handlers.
type App struct {
	DB                *gorm.DB
	Redis             *redisc.Client
	InternalJobSecret string

	Assets          *assetsvc.Service
	Users           *usersvc.Service
	Holdings        *holdingsvc.Service
	Recommendations *recsvc.Service
	Similarity      *simsvc.Service
	Graph           *graphsvc.Service
	Clusters        *clustersvc.Service
	Paths           *pathsvc.Service
	Explanations    *explsvc.Service
	Seed            *seedsvc.Service
}
