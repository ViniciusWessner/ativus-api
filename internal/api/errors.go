package api

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"

	"github.com/ViniciusWessner/ativus/internal/domain"
	"github.com/gin-gonic/gin"
)

func ResponseErrors(c *gin.Context, err error) {
    var parseErr *csv.ParseError

    switch {
    case errors.As(err, &parseErr):
        c.JSON(http.StatusBadRequest, gin.H{
            "success": false,
            "error":   fmt.Sprintf("invalid CSV at line %d", parseErr.Line),
        })

    case errors.Is(err, domain.ErrNotFound):
        c.JSON(http.StatusNotFound, gin.H{
            "success": false,
            "error":   "asset not found",
        })

    default:
        c.JSON(http.StatusInternalServerError, gin.H{
            "success": false,
            "error":   "internal server error",
        })
    }
}