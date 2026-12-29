 package rabbitmq

 const (
	// Exchange de eventos
	AssetsEventsExchange = "ativus.assets.events"

	// Routing key do evento de criacao
	AssetCreatedRoutingKey = "asset.created"

	// Fila consumida pelo worker de assets
	AssetCreatedQueue = "asset.created.worker"
 )
