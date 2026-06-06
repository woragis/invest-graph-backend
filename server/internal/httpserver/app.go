package httpserver

import (
	assetsvc "github.com/unipe/invest-graph/backend/server/internal/asset/service"
	redisc "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// App wires shared infrastructure and domain services for HTTP handlers.
type App struct {
	DB                *gorm.DB
	Redis             *redisc.Client
	InternalJobSecret string

	Assets *assetsvc.Service
}
