package engine

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)


type Engine struct {
    URL    string
    Client *http.Client
}

var GLOBAL_ENGINE *Engine

func ConnectToEngine() error {
    engineURL := os.Getenv("ENGINE_URL")

    if engineURL == "" {
        return fmt.Errorf("ENGINE_URL environment variable is not set")
    }

    client := &http.Client{
        Timeout: 5 * time.Second,
    }

    resp, err := client.Get(engineURL)
    if err != nil {
        return fmt.Errorf("failed to connect to engine: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 500 {
        return fmt.Errorf("engine returned status: %d", resp.StatusCode)
    }

    GLOBAL_ENGINE = &Engine{
        URL:    engineURL,
        Client: client,
    }

    log.Println("Successfully connected to engine:", engineURL)
    return nil
}

