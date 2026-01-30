package traffic

import "context"

type TrafficRepository interface {
	AddTraffic(ctx context.Context, email string, bytes int64) error
	GetUsedTraffic(ctx context.Context, email string) (int64, error)
	GetTrafficLimit(ctx context.Context, email string) (int64, error)
}

type UserDisabler interface {
	DisableUser(ctx context.Context, email string) error
}

type Billing struct {
	repo       TrafficRepository
	disabler   UserDisabler
	multiplier int64
	enforce    bool
}

func NewBilling(r TrafficRepository, d UserDisabler, m int64, e bool) *Billing {
	return &Billing{r, d, m, e}
}

func (b *Billing) Process(ctx context.Context, stats []TrafficStat) {
	for _, s := range stats {
		total := (s.Uplink + s.Downlink) * b.multiplier
		if total <= 0 {
			continue
		}

		_ = b.repo.AddTraffic(ctx, s.Email, total)
		if !b.enforce {
			continue
		}

		used, _ := b.repo.GetUsedTraffic(ctx, s.Email)
		limit, _ := b.repo.GetTrafficLimit(ctx, s.Email)
		if limit > 0 && used >= limit {
			_ = b.disabler.DisableUser(ctx, s.Email)
		}
	}
}
