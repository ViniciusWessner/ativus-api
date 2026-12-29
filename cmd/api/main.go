package main

import (
	"context"

	"github.com/ViniciusWessner/ativus/internal/api"
	"github.com/ViniciusWessner/ativus/internal/config"
	"github.com/ViniciusWessner/ativus/internal/logging"
	"github.com/ViniciusWessner/ativus/internal/rabbitmq"
	"github.com/ViniciusWessner/ativus/internal/repository"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

func main() {
	logger := logging.New()
	defer logger.Sync()

	cfg := config.Load()
	ctx := context.Background()

	pub, err := rabbitmq.New(cfg.RabbitMQURL)
	if err != nil {
		logger.Fatal("não foi possível conectar no RabbitMQ", zap.Error(err))
	}

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURL))
	if err != nil {
		logger.Fatal("nao foi possivel conectar no mongo", zap.Error(err))
	}
	defer client.Disconnect(ctx)

	repo := repository.NewAssetRepo(client, cfg.MongoDB)

	e := api.NewRouter(pub, repo).Serve()

	logger.Info("API rodando", zap.String("porta", cfg.Port))

	if err := e.Run(":" + cfg.Port); err != nil {
		logger.Fatal("erro ao subir o servidor", zap.Error(err))
	}
}
