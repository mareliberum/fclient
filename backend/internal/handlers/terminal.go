package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"transport_card_api/internal/models"
	"transport_card_api/internal/repository"

	"github.com/gin-gonic/gin"
)

type TerminalHandler struct {
	repo *repository.TerminalRepository
}

func NewTerminalHandler(repo *repository.TerminalRepository) *TerminalHandler {
	return &TerminalHandler{repo: repo}
}

type TerminalRequest struct {
	SerialNumber string `json:"serial_number" binding:"required"`
	Address      string `json:"address"`
	Name         string `json:"name" binding:"required"`
	Description  string `json:"description"`
	IsActive     bool   `json:"is_active"`
}

// ListTerminals godoc
// @Summary      List terminals
// @Description  Returns all payment terminals
// @Tags         terminals
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   models.Terminal
// @Router       /terminals [get]
func (h *TerminalHandler) List(c *gin.Context) {
	terminals, err := h.repo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if terminals == nil {
		terminals = []models.Terminal{}
	}
	c.JSON(http.StatusOK, terminals)
}

// GetTerminal godoc
// @Summary      Get terminal
// @Description  Returns a single terminal by ID
// @Tags         terminals
// @Produce      json
// @Security     BearerAuth
// @Param        id  path      int  true  "Terminal ID"
// @Success      200  {object}  models.Terminal
// @Failure      404  {object}  map[string]string
// @Router       /terminals/{id} [get]
func (h *TerminalHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	terminal, err := h.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "terminal not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, terminal)
}

// CreateTerminal godoc
// @Summary      Create terminal
// @Description  Creates a new payment terminal (admin only)
// @Tags         terminals
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      TerminalRequest  true  "Terminal data"
// @Success      201   {object}  models.Terminal
// @Router       /terminals [post]
func (h *TerminalHandler) Create(c *gin.Context) {
	var req TerminalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	terminal := models.Terminal{
		SerialNumber: req.SerialNumber,
		Address:      req.Address,
		Name:         req.Name,
		Description:  req.Description,
		IsActive:     true,
	}
	if err := h.repo.Create(&terminal); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, terminal)
}

// UpdateTerminal godoc
// @Summary      Update terminal
// @Description  Updates an existing terminal (admin only)
// @Tags         terminals
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int              true  "Terminal ID"
// @Param        body  body      TerminalRequest  true  "Terminal data"
// @Success      200   {object}  models.Terminal
// @Router       /terminals/{id} [put]
func (h *TerminalHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req TerminalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	terminal := models.Terminal{
		ID:           id,
		SerialNumber: req.SerialNumber,
		Address:      req.Address,
		Name:         req.Name,
		Description:  req.Description,
		IsActive:     req.IsActive,
	}
	if err := h.repo.Update(&terminal); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, terminal)
}

// DeleteTerminal godoc
// @Summary      Delete terminal
// @Description  Deletes a terminal (admin only)
// @Tags         terminals
// @Produce      json
// @Security     BearerAuth
// @Param        id  path  int  true  "Terminal ID"
// @Success      204
// @Router       /terminals/{id} [delete]
func (h *TerminalHandler) Delete(c *gin.Context) {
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
