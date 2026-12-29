package api

import (
	"encoding/csv"
	"errors"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"

	"github.com/ViniciusWessner/ativus/internal/domain"
	"github.com/ViniciusWessner/ativus/internal/rabbitmq"
	"github.com/ViniciusWessner/ativus/internal/repository"
)

type AssetHandler struct {
	pub  *rabbitmq.Publisher
	repo *repository.AssetRepo
}

func NewAssetHandler(pub *rabbitmq.Publisher, repo *repository.AssetRepo) *AssetHandler {
	return &AssetHandler{pub: pub, repo: repo}
}

func (h *AssetHandler) List(c *gin.Context) {
	assets, err := h.repo.FindAll(c.Request.Context())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, assets)
}

func (h *AssetHandler) Get(c *gin.Context) {
	id := c.Param("id")

	asset, err := h.repo.FindByID(c.Request.Context(), id)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "asset não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, asset)
}

type createAssetRequest struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

func (h *AssetHandler) Create(c *gin.Context) {
	var req createAssetRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset := domain.NewAsset(req.Name, req.Category, req.Description)

	if err := h.pub.Pub(c.Request.Context(), rabbitmq.AssetCreatedRoutingKey, asset); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusAccepted)
}

func (h *AssetHandler) Import(c *gin.Context) {
	file, err := c.FormFile("file")

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "arquivo CSV obrigatorio"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer f.Close()

	reader := csv.NewReader(f)

	if _, err := reader.Read(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CSV vazio ou inválido"})
		return
	}

	published := 0

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		asset := domain.NewAsset(record[0], record[1], record[2])

		if err := h.pub.Pub(c.Request.Context(), rabbitmq.AssetCreatedRoutingKey, asset); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		published++
	}
	c.JSON(http.StatusAccepted, gin.H{"publicados": published})
}
