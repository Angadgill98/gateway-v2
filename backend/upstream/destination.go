package upstream

import (
	"backend/models"
	"fmt"
	"sync"
)






type DestinationStrategy interface {//jsu like traits in rust 
    Next(upstream *models.Upstream) (*models.UpstreamInstance, error)
}

type DESTINATION_MANAGER struct {
    Mutex       sync.RWMutex
    Destinations map[string]DestinationStrategy
}

var DESTINATION_MANAGER_INSTANCE = &DESTINATION_MANAGER{
    Destinations: make(map[string]DestinationStrategy),
}

func (dm *DESTINATION_MANAGER) Get(upstreamID string) (DestinationStrategy, bool) {
    dm.Mutex.RLock()
    defer dm.Mutex.RUnlock()

    strategy, exists := dm.Destinations[upstreamID]
    return strategy, exists
}

func (dm *DESTINATION_MANAGER) Set(upstreamID string, strategy DestinationStrategy) {
    dm.Mutex.Lock()
    defer dm.Mutex.Unlock()

    dm.Destinations[upstreamID] = strategy
}

type RoundRobinStrategy struct {
    Mutex        sync.Mutex
    CurrentIndex int
}

func (rr *RoundRobinStrategy) Next(upstream *models.Upstream) (*models.UpstreamInstance, error) {
    if len(upstream.Destinations) == 0 {
        return nil, fmt.Errorf("no destinations available")
    }

    rr.Mutex.Lock()
    defer rr.Mutex.Unlock()

    total := len(upstream.Destinations)

    for i := 0; i < total; i++ {
        index := rr.CurrentIndex % total
        destination := &upstream.Destinations[index]

        rr.CurrentIndex = (index + 1) % total

        if destination.Healthy {
            return destination, nil
        }
    }

    return nil, fmt.Errorf("no healthy destinations available")
}

type WeightedRoundRobinStrategy struct {
    Mutex          sync.Mutex
    CurrentWeights map[string]int
}

func (wrr *WeightedRoundRobinStrategy) Next(upstream *models.Upstream) (*models.UpstreamInstance, error) {
    if len(upstream.Destinations) == 0 {
        return nil, fmt.Errorf("no destinations available")
    }

    wrr.Mutex.Lock()
    defer wrr.Mutex.Unlock()

    if wrr.CurrentWeights == nil {
        wrr.CurrentWeights = make(map[string]int)
    }

    totalWeight := 0
    var selected *models.UpstreamInstance

    for i := range upstream.Destinations {
        destination := &upstream.Destinations[i]

        if !destination.Healthy || destination.Weight <= 0 {
            continue
        }

        wrr.CurrentWeights[destination.ID] += destination.Weight
        totalWeight += destination.Weight

        if selected == nil || wrr.CurrentWeights[destination.ID] > wrr.CurrentWeights[selected.ID] {
            selected = destination
        }
    }

    if selected == nil {
        return nil, fmt.Errorf("no healthy destinations with positive weights")
    }

    wrr.CurrentWeights[selected.ID] -= totalWeight

    return selected, nil
}


