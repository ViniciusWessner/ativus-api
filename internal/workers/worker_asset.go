package workers

import (
	"context"
	"encoding/json"

	"github.com/ViniciusWessner/ativus/internal/domain"
	"github.com/ViniciusWessner/ativus/internal/rabbitmq"
	"github.com/ViniciusWessner/ativus/internal/repository"
	"go.uber.org/zap"
)

type AssetWorker struct {
	consumer *rabbitmq.Consumer
	repo *repository.AssetRepo
	logger *zap.SugaredLogger
}

func NewAssetWorker(consumer *rabbitmq.Consumer, repo *repository.AssetRepo, logger *zap.SugaredLogger) *AssetWorker  {
	return &AssetWorker{
		consumer: consumer,
		repo: repo,
		logger: logger,
	}
}

func (w *AssetWorker) Run(ctx context.Context)  {
	msgs, err := w.consumer.Consume(
		rabbitmq.AssetCreatedQueue,
		rabbitmq.AssetCreatedRoutingKey,
	)

	if err != nil {
		w.logger.Fatalw("erro ao consumir a fila", "erro", err)
	}

	w.logger.Infof("worker aguardando mensagens na fila: %s", rabbitmq.AssetCreatedQueue)

	for msg := range msgs {
		var asset domain.Asset

		if err := json.Unmarshal(msg.Body, &asset); err != nil {
			w.logger.Errorf("erro ao desserializar msg: %v", err)
			msg.Nack(false, true)
			continue
		}

		if err := w.repo.Upsert(ctx, asset); err != nil {
			w.logger.Errorf("erro ao salvar asset %s: %v", asset.ID, err)
			msg.Nack(false, true)
			continue
		}

		w.logger.Infof("asset %s (%s) processado com sucesso", asset.ID, asset.Name)
		msg.Ack(false)
	}
}