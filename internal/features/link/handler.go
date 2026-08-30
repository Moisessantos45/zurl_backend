package link

import (
	"net/http"
	"strings"
	"zurl/internal/shared/helper"
	"zurl/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

type CreateRequest struct {
	Name    string `json:"name" binding:"required"`
	LongURL string `json:"long_url" binding:"required,url"`
}

type UpdateRequest struct {
	Name    *string `json:"name"`
	LongURL *string `json:"long_url" binding:"omitempty,url"`
}

type Handler struct {
	uc Service
}

func NewHandler(uc Service) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) GetAll(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		c.JSON(400, gin.H{"message": "Invalid auth: " + err.Error()})
		return
	}

	queryParams, err := utils.ParseStateQuery(c)
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}

	results, err := h.uc.List(c.Request.Context(), authID, queryParams.Page, queryParams.PageSize)
	if err != nil {
		c.JSON(500, gin.H{"message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"data": results, "message": "Links retrieved successfully"})
}

func (h *Handler) GetByID(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		c.JSON(400, gin.H{"message": "Invalid auth: " + err.Error()})
		return
	}

	id, err := utils.ValidateParamsId(c, "")
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}

	result, err := h.uc.GetByID(c.Request.Context(), authID, id)
	if err != nil {
		c.JSON(500, gin.H{"message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"data": result, "message": "Link retrieved successfully"})
}

func (h *Handler) Redirect(c *gin.Context) {
	shortURL := c.Param("shortURL")
	if strings.TrimSpace(shortURL) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "shortURL is required"})
		return
	}

	link, err := h.uc.GetByShortURL(c.Request.Context(), shortURL)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Link not found"})
		return
	}

	c.Redirect(http.StatusFound, link.LongURL)
}

func (h *Handler) Create(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		c.JSON(400, gin.H{"message": "Invalid auth: " + err.Error()})
		return
	}

	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "VALIDATION_ERROR",
			"message": "Datos inválidos",
			"errors":  helper.HumanValidationErrors(err),
		})
		return
	}

	result, err := h.uc.Create(c.Request.Context(), authID, req.Name, req.LongURL)
	if err != nil {
		c.JSON(500, gin.H{"message": err.Error()})
		return
	}

	c.JSON(201, gin.H{"data": result, "message": "Link created successfully"})
}

func (h *Handler) Update(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		c.JSON(400, gin.H{"message": "Invalid auth: " + err.Error()})
		return
	}

	id, err := utils.ValidateParamsId(c, "")
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    "VALIDATION_ERROR",
			"message": "Datos inválidos",
			"errors":  helper.HumanValidationErrors(err),
		})
		return
	}

	err = h.uc.Update(c.Request.Context(), authID, id, req.Name, req.LongURL)
	if err != nil {
		c.JSON(500, gin.H{"message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Link updated successfully"})
}
