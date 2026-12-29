package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/lucas-dsl/ai-usage-tracker/api/internal/handler"
	"github.com/lucas-dsl/ai-usage-tracker/api/internal/repository"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(env("AWS_REGION", "us-east-1")))
	if err != nil {
		slog.Error("configuração AWS", "error", err)
		os.Exit(1)
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(env("DYNAMODB_ENDPOINT", "http://localhost:4566"))
	})
	store := repository.Store{Client: client, Table: env("DYNAMODB_TABLE", "usage_events")}
	server := http.Server{Addr: ":" + env("PORT", "8080"), Handler: handler.New(store, slog.Default()), ReadHeaderTimeout: 5 * time.Second}
	if err := server.ListenAndServe(); err != nil {
		slog.Error("servidor HTTP", "error", err)
		os.Exit(1)
	}
}
