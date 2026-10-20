package service

import (
	"context"
	"errors"
	pb "github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
	db "github.com/NastaranMotamed/order-service/internal/database/sqlc"
	"github.com/NastaranMotamed/order-service/internal/dto"
	"testing"
)

type authFake struct{}

func (authFake) ValidateUser(_ context.Context, id int64) (*pb.ValidateUserResponse, error) {
	return &pb.ValidateUserResponse{UserId: id, IsValid: true}, nil
}

type catalogFake struct {
	products []*pb.CatalogProduct
	err      error
}

func (c *catalogFake) BatchGetProducts(context.Context, []int64) ([]*pb.CatalogProduct, error) {
	return c.products, c.err
}

type repositoryFake struct {
	OrderRepository
	order db.Order
	items []db.OrderItem
	calls int
}

func (r *repositoryFake) CreateOrderTx(_ context.Context, o db.CreateOrderParams, items []db.CreateOrderItemParams) (db.Order, []db.OrderItem, error) {
	r.calls++
	r.order = db.Order{ID: 1, UserID: o.UserID, TotalMinor: o.TotalMinor, Currency: o.Currency, Status: o.Status}
	for _, i := range items {
		r.items = append(r.items, db.OrderItem{ProductID: i.ProductID, ProductName: i.ProductName, PriceMinor: i.PriceMinor, Quantity: i.Quantity, Currency: i.Currency, LineTotalMinor: i.LineTotalMinor})
	}
	return r.order, r.items, nil
}

type publisherFake struct{}

func (publisherFake) Publish(context.Context, string, []byte) error { return nil }
func TestCatalogPricing(t *testing.T) {
	for _, name := range []string{"success", "inactive", "missing", "duplicate", "negative quantity", "zero id", "mixed currency", "unsupported currency", "overflow", "sum limit", "catalog failure", "bad response", "minimum"} {
		t.Run(name, func(t *testing.T) {
			repo := &repositoryFake{}
			catalog := &catalogFake{products: []*pb.CatalogProduct{{Id: 1, Name: "Book", PriceMinor: 1250, Currency: "cad", Active: true}, {Id: 2, Name: "Pen", PriceMinor: 199, Currency: "cad", Active: true}}}
			req := dto.CreateOrderRequest{UserID: 7, Items: []dto.CreateOrderItemRequest{{ProductID: 1, Quantity: 2}, {ProductID: 2, Quantity: 3}}}
			switch name {
			case "inactive":
				catalog.products[0].Active = false
			case "missing":
				catalog.products = catalog.products[1:]
			case "duplicate":
				req.Items[1].ProductID = 1
			case "negative quantity":
				req.Items[0].Quantity = -1
			case "zero id":
				req.Items[0].ProductID = 0
			case "mixed currency":
				catalog.products[1].Currency = "usd"
			case "unsupported currency":
				catalog.products[0].Currency = "jpy"
			case "overflow":
				catalog.products[0].PriceMinor = 9223372036854775807
			case "sum limit":
				catalog.products[0].PriceMinor = 49999999
			case "catalog failure":
				catalog.err = errors.New("unavailable")
			case "bad response":
				catalog.products[1].Id = 1
			case "minimum":
				catalog.products[0].PriceMinor = 1
				catalog.products[1].PriceMinor = 1
			}
			service := NewOrderService(repo, publisherFake{}, authFake{}, catalog)
			o, items, err := service.CreateOrder(context.Background(), req)
			if name != "success" {
				if err == nil || repo.calls != 0 {
					t.Fatal("rejected input created order")
				}
				return
			}
			if err != nil || o.TotalMinor != 3097 || o.Currency != "cad" || items[0].LineTotalMinor != 2500 || items[1].LineTotalMinor != 597 {
				t.Fatalf("incorrect price snapshot: %v", err)
			}
			catalog.products[0].PriceMinor = 9900
			catalog.products[0].Name = "Updated"
			if repo.items[0].PriceMinor != 1250 || repo.items[0].ProductName != "Book" || repo.order.TotalMinor != 3097 {
				t.Fatal("catalog update changed snapshot")
			}
		})
	}
}
