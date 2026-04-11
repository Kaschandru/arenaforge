package service

import "context"

// PaymentService defines the contract for payment gateway integrations.
// Implementations: StubPaymentService (dev), Razorpay, Stripe, etc.
type PaymentService interface {
	CreateOrder(ctx context.Context, amount int64, currency string, metadata map[string]string) (orderID string, err error)
	VerifyWebhook(ctx context.Context, payload []byte, signature string) (bool, error)
}
