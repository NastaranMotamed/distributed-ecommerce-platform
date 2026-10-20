package grpcclient

import (
	"context"
	"errors"
	"github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
	"google.golang.org/grpc"
	"testing"
	"time"
)

type fakeAuth struct {
	wait bool
	t    *testing.T
}

func (f fakeAuth) ValidateUser(ctx context.Context, r *proto.ValidateUserRequest, _ ...grpc.CallOption) (*proto.ValidateUserResponse, error) {
	d, ok := ctx.Deadline()
	if !ok || time.Until(d) > 3*time.Second {
		f.t.Error("missing bounded deadline")
	}
	if f.wait {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return &proto.ValidateUserResponse{UserId: r.UserId, IsValid: true}, nil
}
func TestClientDeadline(t *testing.T) {
	c := &Client{client: fakeAuth{t: t}}
	r, err := c.ValidateUser(context.Background(), 7)
	if err != nil || !r.IsValid {
		t.Fatal(err)
	}
	c.client = fakeAuth{wait: true, t: t}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err = c.ValidateUser(ctx, 7)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
