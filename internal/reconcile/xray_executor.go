package reconcile

import (
	"context"

	"github.com/neoforth/xray-agent/internal/xray"
)

type XrayExecutor struct {
	grpcAddr string
	inbound  string
}

func NewXrayExecutor(addr, inbound string) *XrayExecutor {
	return &XrayExecutor{addr, inbound}
}

func (e *XrayExecutor) Add(ctx context.Context, email, uuid string) error {
	return xray.AddUser(ctx, e.grpcAddr, e.inbound, email, uuid)
}

func (e *XrayExecutor) Remove(ctx context.Context, email string) error {
	return xray.RemoveUser(ctx, e.grpcAddr, email)
}
