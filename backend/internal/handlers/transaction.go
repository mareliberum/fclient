package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"transport_card_api/internal/models"
	"transport_card_api/internal/repository"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	repo *repository.TransactionRepository
}

func NewTransactionHandler(repo *repository.TransactionRepository) *TransactionHandler {
	return &TransactionHandler{repo: repo}
}

// List ListTransactions godoc
// @Summary      List transactions
// @Description  Returns paginated transaction list
// @Tags         transactions
// @Produce      json
// @Security     BearerAuth
// @Param        limit   query     int  false  "Limit (default 50)"
// @Param        offset  query     int  false  "Offset (default 0)"
// @Success      200     {array}   models.Transaction
// @Router       /transactions [get]
func (h *TransactionHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	txs, err := h.repo.List(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if txs == nil {
		txs = []models.Transaction{}
	}

	total, _ := h.repo.Count()
	c.JSON(http.StatusOK, gin.H{
		"data":   txs,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// Get GetTransaction godoc
// @Summary      Get transaction
// @Description  Returns a single transaction by ID
// @Tags         transactions
// @Produce      json
// @Security     BearerAuth
// @Param        id  path      int  true  "Transaction ID"
// @Success      200  {object}  models.Transaction
// @Failure      404  {object}  map[string]string
// @Router       /transactions/{id} [get]
func (h *TransactionHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	tx, err := h.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tx)
}

// ListByCard ListCardTransactions godoc
// @Summary      List card transactions
// @Description  Returns all transactions for a specific card
// @Tags         transactions
// @Produce      json
// @Security     BearerAuth
// @Param        id  path      int  true  "Card ID"
// @Success      200      {array}   models.Transaction
// @Router       /cards/{id}/transactions [get]
func (h *TransactionHandler) ListByCard(c *gin.Context) {
	cardID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid card_id"})
		return
	}
	txs, err := h.repo.ListByCard(cardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if txs == nil {
		txs = []models.Transaction{}
	}
	c.JSON(http.StatusOK, txs)
}
