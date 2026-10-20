package catalogclient

import (
	"context"
	pb "github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"time"
)

type Client struct {
	conn *grpc.ClientConn
	rpc  pb.CatalogServiceClient
}

func New(address string) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{conn, pb.NewCatalogServiceClient(conn)}, nil
}
func (c *Client) Close() error { return c.conn.Close() }
func (c *Client) BatchGetProducts(ctx context.Context, ids []int64) ([]*pb.CatalogProduct, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := c.rpc.BatchGetProducts(ctx, &pb.BatchGetProductsRequest{ProductIds: ids})
	if err != nil {
		return nil, err
	}
	return response.Products, nil
}
