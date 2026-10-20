package transport

import (
	"context"
	"github.com/NastaranMotamed/catalog-service/internal/catalog"
	pb "github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testSecret = "unit-test-only-not-a-deployment-secret"

type fakeRepo struct{ writes int }

func (r *fakeRepo) Save(_ context.Context, id int64, in catalog.Input) (catalog.Product, error) {
	r.writes++
	return catalog.Product{ID: 1, Name: in.Name, PriceMinor: in.PriceMinor, Currency: in.Currency, Active: *in.Active}, nil
}
func (r *fakeRepo) Batch(_ context.Context, ids []int64) ([]catalog.Product, error) {
	return []catalog.Product{{ID: ids[0], Name: "Book", PriceMinor: 1250, Currency: "cad", Active: true}}, nil
}
func token(t *testing.T, role string, expired bool) string {
	t.Helper()
	expiry := time.Now().Add(time.Hour)
	if expired {
		expiry = time.Now().Add(-time.Hour)
	}
	s, e := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: 7, Role: role, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expiry)}}).SignedString([]byte(testSecret))
	if e != nil {
		t.Fatal(e)
	}
	return "Bearer " + s
}
func TestAdminWrites(t *testing.T) {
	for _, tc := range []struct {
		role    string
		expired bool
		want    int
	}{{"admin", false, 201}, {"user", false, 403}, {"admin", true, 401}, {"", false, 401}} {
		for _, method := range []string{"POST", "PUT"} {
			repo := &fakeRepo{}
			s := &Server{Repo: repo, Secret: testSecret}
			path := "/api/v1/products"
			want := tc.want
			if method == "PUT" {
				path += "/1"
				if want == 201 {
					want = 200
				}
			}
			req := httptest.NewRequest(method, path, strings.NewReader(`{"name":"Book","price_minor":1250,"currency":"cad","active":true}`))
			if tc.role != "" {
				req.Header.Set("Authorization", token(t, tc.role, tc.expired))
			}
			w := httptest.NewRecorder()
			s.Handler(http.NotFoundHandler()).ServeHTTP(w, req)
			if w.Code != want {
				t.Fatalf("%s %s got %d", method, tc.role, w.Code)
			}
			if want >= 400 && repo.writes != 0 {
				t.Fatal("unauthorized write")
			}
		}
	}
}
func TestBatchGRPC(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	g := grpc.NewServer()
	pb.RegisterCatalogServiceServer(g, &Server{Repo: &fakeRepo{}, Secret: testSecret})
	go g.Serve(listener)
	defer g.Stop()
	conn, err := grpc.NewClient("passthrough:///catalog", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	c := pb.NewCatalogServiceClient(conn)
	for _, tc := range []struct {
		ids  []int64
		auth bool
		want codes.Code
	}{{[]int64{1}, true, codes.OK}, {[]int64{1}, false, codes.Unauthenticated}, {[]int64{1, 1}, true, codes.InvalidArgument}, {nil, true, codes.InvalidArgument}, {[]int64{0}, true, codes.InvalidArgument}, {[]int64{1, 2}, true, codes.NotFound}} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		if tc.auth {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", token(t, "user", false))
		}
		out, err := c.BatchGetProducts(ctx, &pb.BatchGetProductsRequest{ProductIds: tc.ids})
		cancel()
		if status.Code(err) != tc.want {
			t.Fatalf("got %v want %v", err, tc.want)
		}
		if err == nil && out.Products[0].PriceMinor != 1250 {
			t.Fatal("wrong product")
		}
	}
}
func TestInvalidProduct(t *testing.T) {
	for _, body := range []string{`{"name":"A","price_minor":1.5,"currency":"usd","active":true}`, `{"name":"A","price_minor":0,"currency":"usd","active":true}`, `{"name":"A","price_minor":12,"currency":"usd"}`, `{"name":"A","price_minor":12,"currency":"jpy","active":true}`, `{"name":"A","price_minor":12,"currency":"usd","active":true,"price":1}`} {
		repo := &fakeRepo{}
		s := &Server{Repo: repo, Secret: testSecret}
		r := httptest.NewRequest("POST", "/api/v1/products", strings.NewReader(body))
		r.Header.Set("Authorization", token(t, "admin", false))
		w := httptest.NewRecorder()
		s.Handler(http.NotFoundHandler()).ServeHTTP(w, r)
		if w.Code != 400 || repo.writes != 0 {
			t.Fatal("accepted invalid product")
		}
	}
}
