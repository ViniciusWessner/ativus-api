package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ViniciusWessner/ativus/internal/rabbitmq"
	"github.com/ViniciusWessner/ativus/internal/repository"
)

type Router struct {
    pub *rabbitmq.Publisher
    repo *repository.AssetRepo
}

func NewRouter(pub *rabbitmq.Publisher, repo *repository.AssetRepo) *Router {
    return &Router{pub: pub, repo: repo}
}
func (r *Router) assets(g *gin.RouterGroup) {
    h := NewAssetHandler(r.pub, r.repo)
    g.POST("/assets", h.Create)
    g.POST("assets/import", h.Import)
    g.GET("/assets", h.List)
    g.GET("/assets/:id", h.Get)
}

func (r *Router) Serve() *gin.Engine {
    e := gin.Default()

    r.health(e)

    v1 := e.Group("/api/v1")

    r.assets(v1)

    return e
}

func (r *Router) health(e *gin.Engine) {
    e.GET("/health", func (c *gin.Context)  {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })
    
}
