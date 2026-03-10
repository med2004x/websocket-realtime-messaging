package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/med2004x/websocket-realtime-messaging/src/app"
)

func main() {
	logger, err := app.NewLogger(getEnv("LOG_LEVEL", "info"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger error: %v\n", err)
		os.Exit(1)
	}
	hub := app.NewHub()
	server := app.NewServer(hub, logger, getEnv("AUTH_TOKEN", "shared-demo-token"))
	port := getEnv("APP_PORT", "8077")
	if err := http.ListenAndServe(":"+port, server.Handler()); err != nil {
		logger.Error().Err(err).Msg("server exited")
		os.Exit(1)
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
