package httpserver

import (
	redisc "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// App wires shared infrastructure and domain services for HTTP handlers.
type App struct {
	DB                *gorm.DB
	Redis             *redisc.Client
	InternalJobSecret string
}
