package initializer

import (
	"github.com/Prabhat7saini/GoChat/config"
	"github.com/Prabhat7saini/GoChat/shared/clients/redis"
	"go.uber.org/zap"
)

type BaseRepository struct {
}

func NewBaseRepository(redis redis.Client, logger *zap.Logger, cfg *config.Env, baseRepo *BaseRepository) *BaseRepository {

	return &BaseRepository{}
}
