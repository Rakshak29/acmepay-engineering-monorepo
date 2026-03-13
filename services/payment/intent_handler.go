package payment

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type IntentHandler struct {
	Router *Router
}

type CreateIntentRequest struct {
	MerchantID     string `json:"merchant_id"`
	AmountCents    int64  `json:"amount_cents"`
	Currency       string `json:"currency"`
	CardToken      string `json:"card_token"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (h *IntentHandler) HandleCreateIntent(w http.ResponseWriter, r *http.Request) {
	var req CreateIntentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	intent := &PaymentIntent{
		ID:             "pi_" + fmt.Sprintf("%d", time.Now().UnixNano()),
		MerchantID:     req.MerchantID,
		AmountCents:    req.AmountCents,
		Currency:       req.Currency,
		CardToken:      req.CardToken,
		Status:         "PENDING",
		IdempotencyKey: req.IdempotencyKey,
		CreatedAt:      time.Now().UTC(),
	}

	processed, err := h.Router.RouteIntent(r.Context(), intent)
	if err != nil {
		w.WriteHeader(http.StatusPaymentRequired)
		json.NewEncoder(w).Encode(processed)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(processed)
}

// rev: 14 2023-03-29T13:37:00Z

// rev: 124 2024-05-02T14:44:00Z

// rev: 127 2024-05-11T14:05:00Z

// rev: 164 2024-09-17T18:32:00Z

// rev: 167 2024-10-11T11:51:00Z

// rev: 171 2024-11-25T14:51:00Z

// rev: 204 2025-04-18T12:35:00Z

// rev: 243 2025-08-11T10:16:00Z

// rev: 264 2025-11-13T18:11:00Z

// rev: 274 2025-12-30T14:07:00Z

// rev: 291 2026-03-13T09:04:00Z
