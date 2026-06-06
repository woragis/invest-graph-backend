package httpserver

import (
	assetsvc "github.com/unipe/invest-graph/backend/server/internal/asset/service"
	holdingsvc "github.com/unipe/invest-graph/backend/server/internal/holding/service"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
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
}
