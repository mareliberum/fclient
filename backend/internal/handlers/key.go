package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"transport_card_api/internal/models"
	"transport_card_api/internal/repository"

	"github.com/gin-gonic/gin"
)

type KeyHandler struct {
	repo *repository.KeyRepository
}

func NewKeyHandler(repo *repository.KeyRepository) *KeyHandler {
	return &KeyHandler{repo: repo}
}

type KeyRequest struct {
	Name    string `json:"name" binding:"required"`
	Value   string `json:"value" binding:"required"`
	KeyType string `json:"key_type"`
}

// List ListKeys godoc
// @Summary      List all keys
// @Description  Returns all encryption keys
// @Tags         keys
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   models.Key
// @Failure      500  {object}  map[string]string
// @Router       /keys [get]
func (h *KeyHandler) List(c *gin.Context) {
	keys, err := h.repo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if keys == nil {
		keys = []models.Key{}
	}
	c.JSON(http.StatusOK, keys)
}

// Get GetKey godoc
// @Summary      Get key by ID
// @Description  Returns a single encryption key
// @Tags         keys
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Key ID"
// @Success      200  {object}  models.Key
// @Failure      404  {object}  map[string]string
// @Router       /keys/{id} [get]
func (h *KeyHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	key, err := h.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, key)
}

// Create CreateKey godoc
// @Summary      Create key
// @Description  Creates a new encryption key (admin only)
// @Tags         keys
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      KeyRequest  true  "Key data"
// @Success      201   {object}  models.Key
// @Failure      400   {object}  map[string]string
// @Router       /keys [post]
func (h *KeyHandler) Create(c *gin.Context) {
	var req KeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	key := models.Key{
		Name:    req.Name,
		Value:   req.Value,
		KeyType: req.KeyType,
	}
	if key.KeyType == "" {
		key.KeyType = "A"
	}
	if err := h.repo.Create(&key); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, key)
}

// Update UpdateKey godoc
// @Summary      Update key
// @Description  Updates an existing encryption key (admin only)
// @Tags         keys
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int         true  "Key ID"
// @Param        body  body      KeyRequest  true  "Key data"
// @Success      200   {object}  models.Key
// @Failure      400   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Router       /keys/{id} [put]
func (h *KeyHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req KeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	key := models.Key{
		ID:      id,
		Name:    req.Name,
		Value:   req.Value,
		KeyType: req.KeyType,
	}
	if err := h.repo.Update(&key); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, key)
}

// Delete DeleteKey godoc
// @Summary      Delete key
// @Description  Deletes an encryption key (admin only)
// @Tags         keys
// @Produce      json
// @Security     BearerAuth
// @Param        id  path      int  true  "Key ID"
// @Success      204
// @Failure      404  {object}  map[string]string
// @Router       /keys/{id} [delete]
func (h *KeyHandler) Delete(c *gin.Context) {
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
