package handler

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectClientPricing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, body := range []string{
		`{"items":[{"product_id":1,"quantity":2,"price":"0.01"}]}`,
		`{"items":[{"product_id":1,"quantity":2,"price_minor":1}]}`,
		`{"items":[{"product_id":1,"quantity":2,"product_name":"Fake"}]}`,
		`{"items":[],"total":1}`, `{"items":[],"amount":1}`, `{"items":[],"currency":"usd"}`, `{"items":[],"user_id":7}`, `{"items":[]} {}`,
	} {
		r := gin.New()
		r.Use(func(c *gin.Context) { c.Set("user_id", int64(7)) })
		r.POST("/", NewOrderHandler(nil).CreateOrder)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		if w.Code != 400 {
			t.Fatalf("accepted client pricing: %d", w.Code)
		}
	}
}
