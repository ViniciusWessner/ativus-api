package main

import (
	"context"
	"log"

	"github.com/ViniciusWessner/ativus/internal/config"
	"github.com/ViniciusWessner/ativus/internal/logging"
	"github.com/ViniciusWessner/ativus/internal/rabbitmq"
	"github.com/ViniciusWessner/ativus/internal/repository"
	"github.com/ViniciusWessner/ativus/internal/workers"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
    
    logger := logging.New()
    defer logger.Sync()
    sugar := logger.Sugar()

    cfg := config.Load()
    ctx := context.Background()

    consumer, err := rabbitmq.NewConsumer(cfg.RabbitMQURL)
    if err != nil {
        log.Fatal(err)
    }

    client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURL))
    if err != nil {
        log.Fatal(err)
    }
    defer client.Disconnect(ctx)

    repo := repository.NewAssetRepo(client, cfg.MongoDB)

    assetWorker := workers.NewAssetWorker(consumer, repo, sugar)

    logger.Info("worker de assets iniciando")
    assetWorker.Run(ctx)
}