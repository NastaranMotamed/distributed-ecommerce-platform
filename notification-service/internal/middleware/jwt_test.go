package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
	"net/http/httptest"
	"testing"
	"time"
)

func TestJWTValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name   string
		id     int64
		expiry *jwt.NumericDate
		method jwt.SigningMethod
		want   int
	}{{"valid", 7, jwt.NewNumericDate(time.Now().Add(time.Hour)), jwt.SigningMethodHS256, 204}, {"missing expiry", 7, nil, jwt.SigningMethodHS256, 401}, {"expired", 7, jwt.NewNumericDate(time.Now().Add(-time.Hour)), jwt.SigningMethodHS256, 401}, {"negative identity", -1, jwt.NewNumericDate(time.Now().Add(time.Hour)), jwt.SigningMethodHS256, 401}, {"wrong algorithm", 7, jwt.NewNumericDate(time.Now().Add(time.Hour)), jwt.SigningMethodHS384, 401}} {
		t.Run(tc.name, func(t *testing.T) {
			secret := "unit-test-secret-only"
			token, err := jwt.NewWithClaims(tc.method, Claims{UserID: tc.id, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: tc.expiry}}).SignedString([]byte(secret))
			if err != nil {
				t.Fatal(err)
			}
			r := gin.New()
			r.Use(JWTAuthMiddleware(secret, logrus.New()))
			r.GET("/", func(c *gin.Context) { c.Status(204) })
			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatal(w.Code)
			}
		})
	}
}
