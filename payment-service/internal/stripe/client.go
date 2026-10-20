package stripe

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/paymentintent"
	"github.com/stripe/stripe-go/v78/webhook"
	"payment-service/internal/money"
)

type Client interface {
	RetrievePaymentIntent(context.Context, string) (*stripe.PaymentIntent, error)
	CreatePaymentIntent(ctx context.Context, amount int64, currency string, orderID int64, userID int64, idempotencyKey string) (*stripe.PaymentIntent, error)
	VerifyWebhookSignature(payload []byte, signatureHeader string) (stripe.Event, error)
}

type intentAPI interface {
	New(*stripe.PaymentIntentParams) (*stripe.PaymentIntent, error)
	Get(string, *stripe.PaymentIntentParams) (*stripe.PaymentIntent, error)
}
type stripeClientImpl struct {
	intents       intentAPI
	secretKey     string
	webhookSecret string
}

func NewClient(secretKey string, webhookSecret string) Client {

	return &stripeClientImpl{
		secretKey:     secretKey,
		intents:       paymentintent.Client{B: stripe.GetBackend(stripe.APIBackend), Key: secretKey},
		webhookSecret: webhookSecret,
	}
}

func (s *stripeClientImpl) CreatePaymentIntent(ctx context.Context, amount int64, currency string, orderID int64, userID int64, idempotencyKey string) (*stripe.PaymentIntent, error) {
	if !money.SupportedCurrency(currency) || !money.Payable(amount, currency) || idempotencyKey == "" {
		return nil, fmt.Errorf("invalid payment parameters")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amount),
		Currency: stripe.String(strings.ToLower(currency)),
		Metadata: map[string]string{
			"order_id": strconv.FormatInt(orderID, 10),
			"user_id":  strconv.FormatInt(userID, 10),
		},
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
	}

	params.Context = ctx
	params.SetIdempotencyKey(idempotencyKey)

	intent, err := s.intents.New(params)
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

func (s *stripeClientImpl) RetrievePaymentIntent(ctx context.Context, id string) (*stripe.PaymentIntent, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	p := &stripe.PaymentIntentParams{}
	p.Context = ctx
	return s.intents.Get(id, p)
}

// NewClientWithBaseURL supports only an explicitly dummy credential and local fake endpoint.
// It cannot forward a real Stripe key to an alternate host.
func NewClientWithBaseURL(secretKey, webhookSecret, base string) (Client, error) {
	if base == "" {
		return NewClient(secretKey, webhookSecret), nil
	}
	u, err := url.Parse(base)
	if err != nil || secretKey != "test-only-no-provider-access" || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" {
		return nil, fmt.Errorf("invalid fake Stripe configuration")
	}
	if u.Host != "stripe-fake:12111" && u.Hostname() != "127.0.0.1" {
		return nil, fmt.Errorf("fake Stripe must use a local test endpoint")
	}
	backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{URL: stripe.String(base)})
	return &stripeClientImpl{secretKey: secretKey, webhookSecret: webhookSecret, intents: paymentintent.Client{B: backend, Key: secretKey}}, nil
}
