package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	ucpayment "github.com/arenaforge/arenaforge/apps/api/internal/usecase/payment"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

type PaymentHandler struct {
	createEntryFee   *ucpayment.CreateEntryFeeUseCase
	handleWebhook    *ucpayment.HandleWebhookUseCase
	listTransactions *ucpayment.ListTransactionsUseCase
	getTransaction   *ucpayment.GetTransactionUseCase
}

func NewPaymentHandler(
	createEntryFee *ucpayment.CreateEntryFeeUseCase,
	handleWebhook *ucpayment.HandleWebhookUseCase,
	listTransactions *ucpayment.ListTransactionsUseCase,
	getTransaction *ucpayment.GetTransactionUseCase,
) *PaymentHandler {
	return &PaymentHandler{
		createEntryFee:   createEntryFee,
		handleWebhook:    handleWebhook,
		listTransactions: listTransactions,
		getTransaction:   getTransaction,
	}
}

// POST /api/v1/payments/entry-fee
func (h *PaymentHandler) CreateEntryFee(c *fiber.Ctx) error {
	var body struct {
		TournamentID string `json:"tournament_id"`
		Amount       int64  `json:"amount"`
		Currency     string `json:"currency"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	tournamentID, err := parseUUID(body.TournamentID)
	if err != nil {
		return apierror.BadRequest("invalid tournament_id")
	}
	if body.Amount <= 0 {
		return apierror.BadRequest("amount must be positive")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, _ := parseUUID(playerIDStr)

	out, err := h.createEntryFee.Execute(c.UserContext(), ucpayment.CreateEntryFeeInput{
		TournamentID: tournamentID,
		PlayerID:     playerID,
		Amount:       body.Amount,
		Currency:     body.Currency,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}

// POST /api/v1/webhooks/razorpay
func (h *PaymentHandler) RazorpayWebhook(c *fiber.Ctx) error {
	signature := c.Get("X-Razorpay-Signature")
	out, err := h.handleWebhook.Execute(c.UserContext(), ucpayment.HandleWebhookInput{
		Payload:   c.Body(),
		Signature: signature,
	})
	if err != nil {
		if errors.Is(err, ucpayment.ErrInvalidWebhookSignature) {
			return apierror.Unauthorized("invalid webhook signature")
		}
		if errors.Is(err, ucpayment.ErrWebhookPayloadInvalid) {
			return apierror.BadRequest("invalid webhook payload")
		}
		if errors.Is(err, entity.ErrTransactionNotFound) {
			return apierror.NotFound("transaction")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{"status": "ok", "transaction_id": out.Transaction.ID})
}

// POST /api/v1/webhooks/stripe
func (h *PaymentHandler) StripeWebhook(c *fiber.Ctx) error {
	signature := c.Get("Stripe-Signature")
	out, err := h.handleWebhook.Execute(c.UserContext(), ucpayment.HandleWebhookInput{
		Payload:   c.Body(),
		Signature: signature,
	})
	if err != nil {
		if errors.Is(err, ucpayment.ErrInvalidWebhookSignature) {
			return apierror.Unauthorized("invalid webhook signature")
		}
		if errors.Is(err, ucpayment.ErrWebhookPayloadInvalid) {
			return apierror.BadRequest("invalid webhook payload")
		}
		if errors.Is(err, entity.ErrTransactionNotFound) {
			return apierror.NotFound("transaction")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{"status": "ok", "transaction_id": out.Transaction.ID})
}

// GET /api/v1/payments/transactions
func (h *PaymentHandler) ListTransactions(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	out, err := h.listTransactions.Execute(c.UserContext(), ucpayment.ListTransactionsInput{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{"transactions": out.Transactions})
}

// GET /api/v1/payments/transactions/:id
func (h *PaymentHandler) GetTransaction(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid transaction id")
	}
	txn, err := h.getTransaction.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTransactionNotFound) {
			return apierror.NotFound("transaction")
		}
		return apierror.Internal()
	}
	return c.JSON(txn)
}
