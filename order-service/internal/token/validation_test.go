package token

import (
	"github.com/golang-jwt/jwt/v5"
	"testing"
	"time"
)

func TestTokenValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		id     int64
		expiry *jwt.NumericDate
		method jwt.SigningMethod
		valid  bool
	}{{"valid", 7, jwt.NewNumericDate(time.Now().Add(time.Hour)), jwt.SigningMethodHS256, true}, {"missing expiry", 7, nil, jwt.SigningMethodHS256, false}, {"expired", 7, jwt.NewNumericDate(time.Now().Add(-time.Hour)), jwt.SigningMethodHS256, false}, {"negative identity", -1, jwt.NewNumericDate(time.Now().Add(time.Hour)), jwt.SigningMethodHS256, false}, {"wrong algorithm", 7, jwt.NewNumericDate(time.Now().Add(time.Hour)), jwt.SigningMethodHS384, false}} {
		t.Run(tc.name, func(t *testing.T) {
			secret := "unit-test-secret-only"
			token, err := jwt.NewWithClaims(tc.method, UserClaims{UserID: tc.id, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: tc.expiry}}).SignedString([]byte(secret))
			if err != nil {
				t.Fatal(err)
			}
			_, err = NewJWTManager(secret, time.Hour).Verify(token)
			if (err == nil) != tc.valid {
				t.Fatal("incorrect token acceptance")
			}
		})
	}
}
