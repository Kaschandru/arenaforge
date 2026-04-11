package payment

import (
	"context"

	"github.com/google/uuid"
)

// StubPaymentService is a dev/testing stub. Swap with Razorpay/Stripe in production.
type StubPaymentService struct{}

func NewStubPaymentService() *StubPaymentService {
	return &StubPaymentService{}
}

func (s *StubPaymentService) CreateOrder(_ context.Context, amount int64, currency string, metadata map[string]string) (string, error) {
	return "stub_order_" + uuid.New().String(), nil
}

func (s *StubPaymentService) VerifyWebhook(_ context.Context, _ []byte, _ string) (bool, error) {
	return true, nil
}
