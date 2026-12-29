package config

import (
	"os"
)

type Config struct {
	Port        string
	RabbitMQURL string
	MongoURL    string
	MongoDB     string
}

func Load() Config  {
	return Config{
        Port:         getEnv("PORT", "8081"),
        RabbitMQURL:  getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
        MongoURL:     getEnv("MONGO_URL", "mongodb://localhost:27017"),
        MongoDB:      getEnv("MONGO_DB", "ativus"),
	}
}

func getEnv(key, fallback string)  string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}