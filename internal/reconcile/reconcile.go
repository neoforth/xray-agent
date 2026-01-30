package reconcile

import (
	"context"

	"github.com/neoforth/xray-agent/internal/model"
)

type UserExecutor interface {
	Add(ctx context.Context, email, uuid string) error
	Remove(ctx context.Context, email string) error
}

func Reconcile(
	ctx context.Context,
	exec UserExecutor,
	latest map[string]model.UserState,
	cached map[string]model.UserState,
) map[string]model.UserState {

	for email, u := range latest {
		old, ok := cached[email]
		if !ok || old != u {
			_ = exec.Remove(ctx, email)
			if u.Status == "active" {
				_ = exec.Add(ctx, u.Email, u.UUID)
			}
			cached[email] = u
		}
	}

	for email := range cached {
		if _, ok := latest[email]; !ok {
			_ = exec.Remove(ctx, email)
			delete(cached, email)
		}
	}

	return cached
}
