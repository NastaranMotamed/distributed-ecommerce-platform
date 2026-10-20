package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Payload represents the JWT claims
type Payload struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`

	jwt.RegisteredClaims
}

// JWTMaker handles token generation and verification
type JWTMaker struct {
	secretKey   string
	tokenExpiry time.Duration
}

// constructor
func NewJWTMaker(secretKey string) *JWTMaker {
	return &JWTMaker{
		secretKey:   secretKey,
		tokenExpiry: 24 * time.Hour, // default
	}
}

// NewJWTMakerWithExpiry creates a JWTMaker with custom token expiry
func NewJWTMakerWithExpiry(secretKey string, tokenExpiry time.Duration) *JWTMaker {
	return &JWTMaker{
		secretKey:   secretKey,
		tokenExpiry: tokenExpiry,
	}
}

// Generate creates a new JWT token
func (m *JWTMaker) Generate(userID int64, email, role string) (string, error) {
	payload := Payload{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.tokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, payload)

	return token.SignedString([]byte(m.secretKey))
}

// Verify validates token and returns payload
func (m *JWTMaker) Verify(tokenStr string) (*Payload, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&Payload{},
		func(token *jwt.Token) (interface{}, error) {

			// check signing method
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}

			return []byte(m.secretKey), nil
		}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(),
	)

	if err != nil {
		return nil, err
	}

	payload, ok := token.Claims.(*Payload)
	if !ok || !token.Valid || payload.UserID <= 0 {
		return nil, fmt.Errorf("invalid token claims")
	}

	return payload, nil
}
