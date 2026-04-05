package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"transport_card_api/internal/models"
	"transport_card_api/internal/repository"

	"github.com/gin-gonic/gin"
)

type CardHandler struct {
	repo *repository.CardRepository
}

func NewCardHandler(repo *repository.CardRepository) *CardHandler {
	return &CardHandler{repo: repo}
}

type CardRequest struct {
	CardNumber  string  `json:"card_number" binding:"required"`
	Balance     float64 `json:"balance"`
	IsBlocked   bool    `json:"is_blocked"`
	OwnerName   string  `json:"owner_name"`
	PhoneNumber string  `json:"phone_number"`
	KeyID       int64   `json:"key_id" binding:"required"`
}

// List ListCards godoc
// @Summary      List cards
// @Description  Returns all MIFARE transport cards
// @Tags         cards
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   models.Card
// @Router       /cards [get]
func (h *CardHandler) List(c *gin.Context) {
	cards, err := h.repo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if cards == nil {
		cards = []models.Card{}
	}
	c.JSON(http.StatusOK, cards)
}

// Get GetCard godoc
// @Summary      Get card
// @Description  Returns a single card by ID
// @Tags         cards
// @Produce      json
// @Security     BearerAuth
// @Param        id  path      int  true  "Card ID"
// @Success      200  {object}  models.Card
// @Failure      404  {object}  map[string]string
// @Router       /cards/{id} [get]
func (h *CardHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	card, err := h.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "card not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, card)
}

// Create CreateCard godoc
// @Summary      Create card
// @Description  Creates a new MIFARE transport card (admin only)
// @Tags         cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CardRequest  true  "Card data"
// @Success      201   {object}  models.Card
// @Router       /cards [post]
func (h *CardHandler) Create(c *gin.Context) {
	var req CardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	card := models.Card{
		CardNumber:  req.CardNumber,
		Balance:     req.Balance,
		IsBlocked:   req.IsBlocked,
		OwnerName:   req.OwnerName,
		PhoneNumber: req.PhoneNumber,
		KeyID:       req.KeyID,
	}
	if err := h.repo.Create(&card); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, card)
}

// Update UpdateCard godoc
// @Summary      Update card
// @Description  Updates an existing card (admin only)
// @Tags         cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int          true  "Card ID"
// @Param        body  body      CardRequest  true  "Card data"
// @Success      200   {object}  models.Card
// @Router       /cards/{id} [put]
func (h *CardHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req CardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	card := models.Card{
		ID:          id,
		CardNumber:  req.CardNumber,
		Balance:     req.Balance,
		IsBlocked:   req.IsBlocked,
		OwnerName:   req.OwnerName,
		PhoneNumber: req.PhoneNumber,
		KeyID:       req.KeyID,
	}
	if err := h.repo.Update(&card); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, card)
}

// Delete DeleteCard godoc
// @Summary      Delete card
// @Description  Deletes a card (admin only)
// @Tags         cards
// @Produce      json
// @Security     BearerAuth
// @Param        id  path  int  true  "Card ID"
// @Success      204
// @Router       /cards/{id} [delete]
func (h *CardHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
