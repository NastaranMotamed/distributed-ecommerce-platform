package orderclient

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string                 { return e.Message }
func Failure(status int, message string) error { return &Error{status, message} }

type Order struct {
	ID         int64
	UserID     int64
	Status     string
	TotalMinor int64
	Currency   string
}
type Client interface {
	GetOrder(context.Context, string, int64) (Order, error)
}
type HTTPClient struct {
	base   string
	client *http.Client
}

func New(base string) *HTTPClient {
	return &HTTPClient{strings.TrimRight(base, "/"), &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c *HTTPClient) GetOrder(ctx context.Context, bearer string, id int64) (Order, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", c.base+"/api/v1/orders/"+strconv.FormatInt(id, 10), nil)
	if err != nil {
		return Order{}, Failure(503, "order service unavailable")
	}
	req.Header.Set("Authorization", bearer)
	resp, err := c.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return Order{}, Failure(504, "order service timeout")
		}
		return Order{}, Failure(503, "order service unavailable")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 200:
	case 401:
		return Order{}, Failure(401, "authentication required")
	case 403:
		return Order{}, Failure(403, "order access denied")
	case 404:
		return Order{}, Failure(404, "order not found")
	case 409:
		return Order{}, Failure(409, "order is not payable")
	default:
		return Order{}, Failure(503, "order service unavailable")
	}
	var body struct {
		Order Order `json:"order"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil || body.Order.ID != id || body.Order.UserID <= 0 {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Order{}, Failure(504, "order service timeout")
		}
		return Order{}, Failure(503, "invalid order service response")
	}
	return body.Order, nil
}
