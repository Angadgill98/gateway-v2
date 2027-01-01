package healthchecker

import (
	"context"
	"engine/engine/c_error"
	"engine/engine/repo"
	"engine/models"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"
)

type UpstreamHealth struct {
    Mutex       sync.RWMutex
    Destinations map[string]bool
}

type HealthManager struct {
    Mutex    sync.RWMutex
    Health   map[string]*UpstreamHealth
    Routines map[string]context.CancelFunc
    Queue    chan []string
}

type HealthCheckTask struct {
    InstanceID string
}

var HEALTH_MANAGER = &HealthManager{
    Health:   make(map[string]*UpstreamHealth),
    Routines: make(map[string]context.CancelFunc),
    Queue:    make(chan []string, 1000),
}

func (hm *HealthManager) Check(upstreamID string, destination string) (bool, error) {
    hm.Mutex.RLock()
    upstreamHealth, exists := hm.Health[upstreamID]
    hm.Mutex.RUnlock()

    if !exists {
        return false, c_error.ErrUpstreamNotFound
    }

    upstreamHealth.Mutex.RLock()
    healthy, destinationExists := upstreamHealth.Destinations[destination]
    upstreamHealth.Mutex.RUnlock()

    if !destinationExists {
        return false, c_error.ErrDestinationNotFound
    }

    return healthy, nil
}

func (hm *HealthManager) Set(upstreamID string, destinationID string, healthy bool) {
    hm.Mutex.Lock()

    upstreamHealth, exists := hm.Health[upstreamID]
    if !exists {
        upstreamHealth = &UpstreamHealth{
            Destinations: make(map[string]bool),
        }
        hm.Health[upstreamID] = upstreamHealth
    }

    hm.Mutex.Unlock()

    upstreamHealth.Mutex.Lock()
    upstreamHealth.Destinations[destinationID] = healthy
    upstreamHealth.Mutex.Unlock()
}

func (hm *HealthManager) Init() error {
    routines := 10

    if value := os.Getenv("HEALTH_MANAGER_ROUTINES"); value != "" {
        count, err := strconv.Atoi(value)
        if err != nil || count <= 0 {
            return fmt.Errorf("invalid HEALTH_MANAGER_ROUTINES value")
        }
        routines = count
    }

    count, err := repo.GLOBAL_DB.DestinationRepo.CountAllDestinations(context.Background())
    if err != nil {
        return err
    }

    if count == 0 {
        return nil
    }

    batchItems := (count + routines - 1) / routines

    var wg sync.WaitGroup

    type BatchResult struct {
        Destinations map[string][]*models.UpstreamInstance
        Err          error
    }

    results := make([]BatchResult, routines)

    for i := 0; i < routines; i++ {
        offset := i * batchItems

        if offset >= count {
            break
        }

        wg.Add(1)

        go func(index, offset int) {
            defer wg.Done()

            batch, err := repo.GLOBAL_DB.DestinationRepo.GetAllDestinations(
                context.Background(), batchItems, offset,
            )

            results[index] = BatchResult{
                Destinations: batch,
                Err:          err,
            }
        }(i, offset)
    }

    wg.Wait()

    for _, result := range results {
        if result.Err != nil {
            return fmt.Errorf("failed to get destinations: %w", result.Err)
        }

        for upstreamID, instances := range result.Destinations {
            for _, dest := range instances {
                hm.AddDestination(upstreamID, dest)
            }
        }
    }

    return nil
}

func (hm *HealthManager)AddDestination(upstreamID string, upstreamInstance *models.UpstreamInstance) {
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

func (hm *HealthManager)RemoveDestination(upstream_id string, instance_id string) {
    HEALTH_MANAGER.Mutex.RLock()
    upstreamHealth, exists := HEALTH_MANAGER.Health[upstream_id]
    HEALTH_MANAGER.Mutex.RUnlock()

    if !exists {
        return
    }

    upstreamHealth.Mutex.Lock()
    delete(upstreamHealth.Destinations, instance_id)
    upstreamHealth.Mutex.Unlock()

    CancelRoutine(instance_id)
}

func CancelRoutine(instance_id string) {
    HEALTH_MANAGER.Mutex.Lock()
    cancel, exists := HEALTH_MANAGER.Routines[instance_id]
    if exists {
        delete(HEALTH_MANAGER.Routines, instance_id)
    }
    HEALTH_MANAGER.Mutex.Unlock()

    if exists {
        cancel()
    }
}



