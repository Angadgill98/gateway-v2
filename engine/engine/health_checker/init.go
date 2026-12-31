package healthchecker


import (
	"engine/models"
	"context"
	"net/http"
	"net/url"
	"sync"
	"time"
)

type HealthManager  struct {
    Mutex  sync.RWMutex
    Health map[string]map[string]bool //upstream id ,instace id, healthstatus
    Routines map[string]context.CancelFunc //instance id , routine ctx 
}

var HEALTH_MANAGER = &HealthManager{
	Mutex:    sync.RWMutex{},
    Health:   make(map[string]map[string]bool),
    Routines: make(map[string]context.CancelFunc),
}

func (hm *HealthManager) Check(upstreamID string, destination *models.UpstreamInstance) (bool, error) {
    hm.Mutex.RLock()
    destinations, exists := hm.Health[upstreamID]

    if exists {
        healthy, destinationExists := destinations[destination.ID]
        hm.Mutex.RUnlock()

        if destinationExists {
            return healthy, nil
        }
    } else {
        hm.Mutex.RUnlock()
    }

    hm.Set(upstreamID, destination.ID, destination.Healthy)

    go StartHealthCheck(upstreamID, destination)

    return false, nil
}

func (hm *HealthManager) Set(upstreamID string, destinationID string, healthy bool) {
    hm.Mutex.Lock()
    defer hm.Mutex.Unlock()

    if hm.Health == nil {
        hm.Health = make(map[string]map[string]bool)
    }

    if hm.Health[upstreamID] == nil {
        hm.Health[upstreamID] = make(map[string]bool)
    }

    hm.Health[upstreamID][destinationID] = healthy
}

func StartHealthCheck(upstreamID string, upstreamInstance *models.UpstreamInstance) {
    ctx, cancel := context.WithCancel(context.Background())

    HEALTH_MANAGER.Mutex.Lock()
    
    if previousCancel, exists := HEALTH_MANAGER.Routines[upstreamInstance.ID]; exists {
        previousCancel()
    }
    
    HEALTH_MANAGER.Routines[upstreamInstance.ID] = cancel
    
    HEALTH_MANAGER.Mutex.Unlock()

    interval := time.Duration(upstreamInstance.HealthCheckInterval) * time.Second
    if interval <= 0 {
        interval = 10 * time.Second
    }

    client := &http.Client{Timeout: 3 * time.Second}
    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    failureCount := 0

    for {
        target, err := url.JoinPath(upstreamInstance.URL, upstreamInstance.HealthCheckRoute)
        healthy := false

        if err == nil {
            resp, err := client.Get(target)
            if err == nil {
                healthy = resp.StatusCode >= 200 && resp.StatusCode < 300
                resp.Body.Close()
            }
        }

        if healthy {
            failureCount = 0
        } else {
            failureCount++
        }

        HEALTH_MANAGER.Set(upstreamID, upstreamInstance.ID, healthy)

        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
        }
    }
}