package api

import (
	"errors"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gocarina/gocsv"

	"github.com/ViniciusWessner/ativus/internal/domain"
	"github.com/ViniciusWessner/ativus/internal/rabbitmq"
	"github.com/ViniciusWessner/ativus/internal/repository"
)

type AssetHandler struct {
	pub  *rabbitmq.Publisher
	repo *repository.AssetRepo
}

type assetCSV struct {
	TagNumber   string `csv:"tagNumber"`
	Name        string `csv:"name"`
	Category    string `csv:"category"`
	Description string `csv:"description"`
}

type createAssetRequest struct {
	TagNumber   string `json:"tagNumber"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

type updateAssetRequest struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

func NewAssetHandler(pub *rabbitmq.Publisher, repo *repository.AssetRepo) *AssetHandler {
	return &AssetHandler{pub: pub, repo: repo}
}

func (h *AssetHandler) ListAll(c *gin.Context) {
	assets, err := h.repo.FindAll(c.Request.Context())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": assets})
}

func (h *AssetHandler) GetByTagNumber(c *gin.Context) {
	tagNumber := c.Param("tagNumber")

	asset, err := h.repo.FindByTagNumber(c.Request.Context(), tagNumber)

	if err != nil {
		ResponseErrors(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": asset})
}

func (h *AssetHandler) Create(c *gin.Context) {
	var req createAssetRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	_, err := h.repo.FindByTagNumber(c.Request.Context(), req.TagNumber)
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "error": "tagNumber already exists"})
		return
	}

	if !errors.Is(err, domain.ErrNotFound) {
		ResponseErrors(c, err)
		return
	}

	asset := domain.NewAsset(req.TagNumber, req.Name, req.Category, req.Description)

	if err := h.pub.Pub(c.Request.Context(), rabbitmq.AssetCreatedRoutingKey, asset); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"success": true})
}

func (h *AssetHandler) Update(c *gin.Context) {
	tagNumber := c.Param("tagNumber")

	var req updateAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	// valida: precisa existir
	_, err := h.repo.FindByTagNumber(c.Request.Context(), tagNumber)
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "asset not found"})
		return
	}
	if err != nil {
		ResponseErrors(c, err)
		return
	}

	asset := domain.NewAsset(tagNumber, req.Name, req.Category, req.Description)

	if err := h.pub.Pub(c.Request.Context(), rabbitmq.AssetCreatedRoutingKey, asset); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"success": true})
}

func (h *AssetHandler) Import(c *gin.Context) {
	file, err := c.FormFile("file")

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "csv file is required"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer f.Close()

	var rows []assetCSV

	if err := gocsv.Unmarshal(f, &rows); err != nil {
		ResponseErrors(c, err)
		return
	}

	published := 0
	for _, row := range rows {
		asset := domain.NewAsset(row.TagNumber, row.Name, row.Category, row.Description)

		if err := h.pub.Pub(c.Request.Context(), rabbitmq.AssetCreatedRoutingKey, asset); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
			return
		}
		published++
	}

	c.JSON(http.StatusAccepted, gin.H{
		"success":   true,
		"published": published,
	})
}

func (h *AssetHandler) Delete(c *gin.Context) {
    tagNumber := c.Param("tagNumber")

    err := h.repo.DeleteByTagNumber(c.Request.Context(), tagNumber)
    if errors.Is(err, domain.ErrNotFound) {
        c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "asset not found"})
        return
    }
    if err != nil {
        ResponseErrors(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{"success": true})
}