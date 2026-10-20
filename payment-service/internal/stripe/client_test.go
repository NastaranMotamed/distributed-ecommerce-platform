package stripe

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/stripe/stripe-go/v78"
	"testing"
	"time"
)

func TestWebhookSignature(t *testing.T) {
	const secret = "dummy-webhook-secret-for-unit-tests"
	payload := []byte(fmt.Sprintf(`{"id":"evt_fake","object":"event","api_version":%q,"type":"payment_intent.succeeded","data":{"object":{"id":"pi_fake"}}}`, stripe.APIVersion))
	sign := func(body []byte, timestamp time.Time, key string) string {
		mac := hmac.New(sha256.New, []byte(key))
		fmt.Fprintf(mac, "%d.%s", timestamp.Unix(), body)
		return fmt.Sprintf("t=%d,v1=%x", timestamp.Unix(), mac.Sum(nil))
	}
	now := time.Now()
	for _, tc := range []struct {
		name, signature, secret string
		body                    []byte
		valid                   bool
	}{
		{"valid", sign(payload, now, secret), secret, payload, true},
		{"missing", "", secret, payload, false},
		{"wrong secret", sign(payload, now, "wrong-test-secret"), secret, payload, false},
		{"tampered", sign(payload, now, secret), secret, append(append([]byte{}, payload...), ' '), false},
		{"expired", sign(payload, now.Add(-10*time.Minute), secret), secret, payload, false},
		{"unconfigured", sign(payload, now, secret), "", payload, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &stripeClientImpl{webhookSecret: tc.secret}
			event, err := client.VerifyWebhookSignature(tc.body, tc.signature)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if tc.valid && event.ID != "evt_fake" {
				t.Fatal("unexpected event")
			}
		})
	}
}

type fakeIntents struct {
	t     *testing.T
	calls int
	wait  bool
}

func (f *fakeIntents) New(p *stripe.PaymentIntentParams) (*stripe.PaymentIntent, error) {
	f.calls++
	if *p.Amount != 1250 || *p.Currency != "usd" || *p.IdempotencyKey != "attempt-test" || p.Confirm != nil || p.PaymentMethod != nil {
		f.t.Fatal("unsafe Stripe parameters")
	}
	deadline, ok := p.Context.Deadline()
	if !ok || time.Until(deadline) > 10*time.Second {
		f.t.Fatal("missing deadline")
	}
	if f.wait {
		<-p.Context.Done()
		return nil, p.Context.Err()
	}
	return &stripe.PaymentIntent{ID: "pi_fake"}, nil
}
func (f *fakeIntents) Get(id string, p *stripe.PaymentIntentParams) (*stripe.PaymentIntent, error) {
	return &stripe.PaymentIntent{ID: id}, nil
}
func TestStripeParameters(t *testing.T) {
	f := &fakeIntents{t: t}
	c := &stripeClientImpl{intents: f}
	if _, err := c.CreatePaymentIntent(context.Background(), 1250, "usd", 1, 7, "attempt-test"); err != nil {
		t.Fatal(err)
	}
	for _, amount := range []int64{-1, 0, 1, 100000000} {
		if _, err := c.CreatePaymentIntent(context.Background(), amount, "usd", 1, 7, "attempt-test"); err == nil {
			t.Fatal("accepted invalid amount")
		}
	}
	if f.calls != 1 {
		t.Fatal("invalid input reached Stripe")
	}
}
func TestStripeDeadline(t *testing.T) {
	f := &fakeIntents{t: t, wait: true}
	c := &stripeClientImpl{intents: f}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := c.CreatePaymentIntent(ctx, 1250, "usd", 1, 7, "attempt-test")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestFakeEndpointGuard(t *testing.T) {
	for _, tc := range []struct{ key, url string }{{"real-key-must-not-be-forwarded", "http://127.0.0.1:12111"}, {"test-only-no-provider-access", "https://api.stripe.com"}, {"test-only-no-provider-access", "http://untrusted.invalid"}} {
		if _, err := NewClientWithBaseURL(tc.key, "dummy", tc.url); err == nil {
			t.Fatal("unsafe endpoint accepted")
		}
	}
}
