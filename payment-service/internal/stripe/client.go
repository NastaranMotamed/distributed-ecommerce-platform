package stripe

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/paymentintent"
	"github.com/stripe/stripe-go/v78/webhook"
)

type Client interface {
	CreatePaymentIntent(ctx context.Context, amount string, currency string, orderID int64, userID int64, paymentMethodID string) (*stripe.PaymentIntent, error)
	VerifyWebhookSignature(payload []byte, signatureHeader string) (stripe.Event, error)
}

type stripeClientImpl struct {
	secretKey     string
	webhookSecret string
}

func NewClient(secretKey string, webhookSecret string) Client {
	stripe.Key = secretKey
	return &stripeClientImpl{
		secretKey:     secretKey,
		webhookSecret: webhookSecret,
	}
}

func (s *stripeClientImpl) CreatePaymentIntent(ctx context.Context, amount string, currency string, orderID int64, userID int64, paymentMethodID string) (*stripe.PaymentIntent, error) {
	if currency == "" {
		currency = "usd"
	}

	amountCents, err := convertAmountToCents(amount)
	if err != nil {
		return nil, err
	}

	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amountCents),
		Currency: stripe.String(strings.ToLower(currency)),
		Metadata: map[string]string{
			"order_id": strconv.FormatInt(orderID, 10),
			"user_id":  strconv.FormatInt(userID, 10),
		},
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
	}

	if paymentMethodID != "" {
		params.PaymentMethod = stripe.String(paymentMethodID)
		params.Confirm = stripe.Bool(true)
	}

	intent, err := paymentintent.New(params)
	if err != nil {
		return nil, fmt.Errorf("stripe payment intent creation failed: %w", err)
	}

	return intent, nil
}

func (s *stripeClientImpl) VerifyWebhookSignature(payload []byte, signatureHeader string) (stripe.Event, error) {
	if s.webhookSecret == "" {
		return stripe.Event{}, fmt.Errorf("stripe webhook secret is not configured")
	}

	return webhook.ConstructEvent(payload, signatureHeader, s.webhookSecret)
}

func convertAmountToCents(amount string) (int64, error) {
	if strings.TrimSpace(amount) == "" {
		return 0, fmt.Errorf("amount is required")
	}

	value, err := decimal.NewFromString(amount)
	if err != nil {
		return 0, fmt.Errorf("invalid amount format: %w", err)
	}

	cents := value.Mul(decimal.NewFromInt(100))
	if !cents.IsInteger() {
		return 0, fmt.Errorf("payment amount must have at most two decimal places")
	}

	return cents.IntPart(), nil
}
