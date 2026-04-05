package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"transport_card_api/internal/models"
	"transport_card_api/internal/repository"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	cardRepo        *repository.CardRepository
	terminalRepo    *repository.TerminalRepository
	transactionRepo *repository.TransactionRepository
	keyRepo         *repository.KeyRepository
}

func NewPaymentHandler(
	cardRepo *repository.CardRepository,
	terminalRepo *repository.TerminalRepository,
	transactionRepo *repository.TransactionRepository,
	keyRepo *repository.KeyRepository,
) *PaymentHandler {
	return &PaymentHandler{
		cardRepo:        cardRepo,
		terminalRepo:    terminalRepo,
		transactionRepo: transactionRepo,
		keyRepo:         keyRepo,
	}
}

type AuthorizeRequest struct {
	CardNumber     string  `json:"card_number" binding:"required"`
	Amount         float64 `json:"amount" binding:"required,gt=0"`
	TerminalSerial string  `json:"terminal_serial" binding:"required"`
}

type AuthorizeResponse struct {
	Authorized    bool    `json:"authorized"`
	TransactionID int64   `json:"transaction_id,omitempty"`
	Message       string  `json:"message"`
	NewBalance    float64 `json:"new_balance,omitempty"`
}

// Authorize godoc
// @Summary      Authorize payment
// @Description  Authorizes a payment transaction for a transport card. Checks card validity and balance.
// @Tags         payment
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      AuthorizeRequest   true  "Payment authorization request"
// @Success      200   {object}  AuthorizeResponse
// @Failure      400   {object}  map[string]string
// @Failure      422   {object}  AuthorizeResponse
// @Router       /payment/authorize [post]
func (h *PaymentHandler) Authorize(c *gin.Context) {
	var req AuthorizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	terminal, err := h.terminalRepo.GetBySerial(req.TerminalSerial)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnprocessableEntity, AuthorizeResponse{
				Authorized: false,
				Message:    "terminal not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !terminal.IsActive {
		c.JSON(http.StatusUnprocessableEntity, AuthorizeResponse{
			Authorized: false,
			Message:    "terminal is inactive",
		})
		return
	}

	card, err := h.cardRepo.GetByNumber(req.CardNumber)
	if err != nil {
		if err == sql.ErrNoRows {
			txRecord := &models.Transaction{
				Amount:       req.Amount,
				CardID:       0,
				TerminalID:   terminal.ID,
				Status:       "declined",
				ErrorMessage: "card not found",
			}
			_ = h.recordDeclined(txRecord, terminal.ID)
			c.JSON(http.StatusUnprocessableEntity, AuthorizeResponse{
				Authorized: false,
				Message:    "card not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if card.IsBlocked {
		txRecord := &models.Transaction{
			Amount:       req.Amount,
			CardID:       card.ID,
			TerminalID:   terminal.ID,
			Status:       "declined",
			ErrorMessage: "card is blocked",
		}
		_ = h.recordDeclined(txRecord, terminal.ID)
		c.JSON(http.StatusUnprocessableEntity, AuthorizeResponse{
			Authorized: false,
			Message:    "card is blocked",
		})
		return
	}

	if card.Balance < req.Amount {
		txRecord := &models.Transaction{
			Amount:       req.Amount,
			CardID:       card.ID,
			TerminalID:   terminal.ID,
			Status:       "declined",
			ErrorMessage: fmt.Sprintf("insufficient funds: balance %.2f, required %.2f", card.Balance, req.Amount),
		}
		_ = h.recordDeclined(txRecord, terminal.ID)
		c.JSON(http.StatusUnprocessableEntity, AuthorizeResponse{
			Authorized: false,
			Message:    fmt.Sprintf("insufficient funds: balance %.2f", card.Balance),
		})
		return
	}

	sqlTx, err := h.transactionRepo.BeginTx()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}

	newBalance := card.Balance - req.Amount

	txRecord := &models.Transaction{
		Amount:     req.Amount,
		CardID:     card.ID,
		TerminalID: terminal.ID,
		Status:     "approved",
	}

	if err := h.transactionRepo.CreateWithTx(sqlTx, txRecord); err != nil {
		_ = sqlTx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record transaction"})
		return
	}

	if err := h.transactionRepo.UpdateBalanceWithTx(sqlTx, card.ID, newBalance); err != nil {
		_ = sqlTx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update balance"})
		return
	}

	if err := sqlTx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transaction"})
		return
	}

	c.JSON(http.StatusOK, AuthorizeResponse{
		Authorized:    true,
		TransactionID: txRecord.ID,
		Message:       "payment authorized",
		NewBalance:    newBalance,
	})
}

func (h *PaymentHandler) recordDeclined(txRecord *models.Transaction, terminalID int64) error {
	if txRecord.CardID == 0 {
		return nil
	}
	txRecord.TerminalID = terminalID
	sqlTx, err := h.transactionRepo.BeginTx()
	if err != nil {
		return err
	}
	if err := h.transactionRepo.CreateWithTx(sqlTx, txRecord); err != nil {
		_ = sqlTx.Rollback()
		return err
	}
	return sqlTx.Commit()
}

type KeyLoadResponse struct {
	Keys []models.Key `json:"keys"`
}

// LoadKeys godoc
// @Summary      Load keys for terminal
// @Description  Returns all available encryption keys for MIFARE card decryption
// @Tags         payment
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  KeyLoadResponse
// @Failure      500  {object}  map[string]string
// @Router       /payment/keys [get]
func (h *PaymentHandler) LoadKeys(c *gin.Context) {
	keys, err := h.keyRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if keys == nil {
		keys = []models.Key{}
	}
	c.JSON(http.StatusOK, KeyLoadResponse{Keys: keys})
}
