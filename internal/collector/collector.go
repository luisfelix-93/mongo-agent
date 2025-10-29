package collector

import (
	"context"
	"mongo-agent/internal/domain"
)

type Service interface {
	Collect(ctx context.Context) (*domain.Metrics, error)
	Close(ctx context.Context)
}
