package xray

import (
	"context"

	command "github.com/xtls/xray-core/app/proxyman/command"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/proxy/vless"
	"google.golang.org/grpc"
)

// AddUser adds or updates a user via AlterInbound.
func AddUser(
	ctx context.Context,
	grpcAddr string,
	inboundTag string,
	email string,
	uuid string,
) error {
	conn, err := grpc.DialContext(ctx, grpcAddr, grpc.WithInsecure())
	if err != nil {
		return err
	}
	defer conn.Close()

	client := command.NewHandlerServiceClient(conn)

	account := &vless.Account{
		Id: uuid,
	}

	_, err = client.AlterInbound(ctx, &command.AlterInboundRequest{
		Tag: inboundTag,
		Operation: serial.ToTypedMessage(&command.AddUserOperation{
			User: &protocol.User{
				Email: email,
				Account: serial.ToTypedMessage(account),
			},
		}),
	})

	return err
}

// RemoveUser removes a user via AlterInbound.
func RemoveUser(
	ctx context.Context,
	grpcAddr string,
	email string,
) error {
	conn, err := grpc.DialContext(ctx, grpcAddr, grpc.WithInsecure())
	if err != nil {
		return err
	}
	defer conn.Close()

	client := command.NewHandlerServiceClient(conn)

	_, err = client.AlterInbound(ctx, &command.AlterInboundRequest{
		Operation: serial.ToTypedMessage(&command.RemoveUserOperation{
			Email: email,
		}),
	})

	return err
}
