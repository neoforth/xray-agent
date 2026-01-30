package repository

import "context"

type TrafficRepository interface {
	AddTraffic(ctx context.Context, email string, bytes int64) error
	GetUsedTraffic(ctx context.Context, email string) (int64, error)
	GetTrafficLimit(ctx context.Context, email string) (int64, error)
}
