package traffic

import (
	"context"

	"github.com/neoforth/xray-agent/internal/xray"
)

// XrayUserDisabler adapts Xray RemoveUser to Billing.UserDisabler.
type XrayUserDisabler struct {
	grpcAddr string
}

func NewXrayUserDisabler(grpcAddr string) *XrayUserDisabler {
	return &XrayUserDisabler{grpcAddr: grpcAddr}
}

func (d *XrayUserDisabler) DisableUser(ctx context.Context, email string) error {
	return xray.RemoveUser(ctx, d.grpcAddr, email)
}
