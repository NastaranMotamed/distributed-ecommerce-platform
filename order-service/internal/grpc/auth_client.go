package grpc
package grpcclient

import (
    "context"

    "github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
    "google.golang.org/grpc"
)

type Client struct {
    client proto.AuthServiceClient
}

func NewClient(conn *grpc.ClientConn) *Client {
    return &Client{client: proto.NewAuthServiceClient(conn)}
}

func (c *Client) ValidateUser(ctx context.Context, userID int64) (*proto.ValidateUserResponse, error) {
    return c.client.ValidateUser(ctx, &proto.ValidateUserRequest{UserId: userID})
}
