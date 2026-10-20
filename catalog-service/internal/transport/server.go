package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/NastaranMotamed/catalog-service/internal/catalog"
	pb "github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}
type Server struct {
	pb.UnimplementedCatalogServiceServer
	Repo   catalog.Repository
	Secret string
}

func (s *Server) authenticate(header string) (*Claims, error) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return nil, errors.New("authentication required")
	}
	c := &Claims{}
	tok, err := jwt.ParseWithClaims(parts[1], c, func(*jwt.Token) (any, error) { return []byte(s.Secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !tok.Valid || c.UserID <= 0 {
		return nil, errors.New("invalid token")
	}
	return c, nil
}
func (s *Server) BatchGetProducts(ctx context.Context, req *pb.BatchGetProductsRequest) (*pb.BatchGetProductsResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	headers := md.Get("authorization")
	if len(headers) != 1 {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}
	if _, err := s.authenticate(headers[0]); err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	if len(req.ProductIds) == 0 || len(req.ProductIds) > 100 {
		return nil, status.Error(codes.InvalidArgument, "batch must contain 1 to 100 IDs")
	}
	seen := map[int64]bool{}
	for _, id := range req.ProductIds {
		if id <= 0 || seen[id] {
			return nil, status.Error(codes.InvalidArgument, "IDs must be positive and unique")
		}
		seen[id] = true
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	products, err := s.Repo.Batch(ctx, req.ProductIds)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "catalog unavailable")
	}
	if len(products) != len(req.ProductIds) {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	out := &pb.BatchGetProductsResponse{}
	for _, p := range products {
		out.Products = append(out.Products, &pb.CatalogProduct{Id: p.ID, Name: p.Name, PriceMinor: p.PriceMinor, Currency: p.Currency, Active: p.Active})
	}
	return out, nil
}
func (s *Server) Handler(health http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /health", health)
	mux.HandleFunc("POST /api/v1/products", s.save)
	mux.HandleFunc("PUT /api/v1/products/{id}", s.save)
	mux.HandleFunc("GET /api/v1/products/{id}", s.get)
	return mux
}
func respond(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func failure(w http.ResponseWriter, code int, msg string) {
	respond(w, code, map[string]string{"error": msg})
}
func (s *Server) save(w http.ResponseWriter, r *http.Request) {
	claims, err := s.authenticate(r.Header.Get("Authorization"))
	if err != nil {
		failure(w, 401, "authentication required")
		return
	}
	if claims.Role != "admin" {
		failure(w, 403, "admin access required")
		return
	}
	id := int64(0)
	if r.Method == http.MethodPut {
		id, err = strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			failure(w, 400, "invalid product id")
			return
		}
	}
	var in catalog.Input
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		failure(w, 400, "invalid product input")
		return
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		failure(w, 400, "expected one JSON object")
		return
	}
	if in.Validate() != nil {
		failure(w, 400, catalog.ErrInvalid.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	p, err := s.Repo.Save(ctx, id, in)
	if errors.Is(err, sql.ErrNoRows) {
		failure(w, 404, "product not found")
		return
	}
	if err != nil {
		failure(w, 503, "catalog unavailable")
		return
	}
	code := 200
	if id == 0 {
		code = 201
	}
	respond(w, code, p)
}
func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	if _, err := s.authenticate(r.Header.Get("Authorization")); err != nil {
		failure(w, 401, "authentication required")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		failure(w, 400, "invalid product id")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	ps, err := s.Repo.Batch(ctx, []int64{id})
	if err != nil {
		failure(w, 503, "catalog unavailable")
		return
	}
	if len(ps) != 1 {
		failure(w, 404, "product not found")
		return
	}
	respond(w, 200, ps[0])
}
