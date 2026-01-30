package xray

import (
	"context"

	handler "github.com/xtls/xray-core/app/proxyman/command"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/proxy/vless"
	"google.golang.org/grpc"
)

func AddUser(
	ctx context.Context,
	grpcAddr string,
	inbound string,
	email string,
	uuid string,
) error {
	conn, err := grpc.DialContext(ctx, grpcAddr, grpc.WithInsecure())
	if err != nil {
		return err
	}
	defer conn.Close()

	client := handler.NewHandlerServiceClient(conn)

	_, err = client.AddUser(ctx, &handler.AddUserRequest{
		InboundTag: inbound,
		User: &protocol.User{
			Email: email,
			Account: &vless.Account{
				Id: uuid,
			},
		},
	})
	return err
}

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

	client := handler.NewHandlerServiceClient(conn)
	_, err = client.RemoveUser(ctx, &handler.RemoveUserRequest{
		Email: email,
	})
	return err
}
