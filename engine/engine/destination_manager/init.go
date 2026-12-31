package destinationmanager

import (
	"engine/models"
	"fmt"
	"sync"
)


type UpstreamStrategy interface {//jsu like traits in rust 
    Next() (string, error)
    AddDestination(destinationID string, weight int) error
    RemoveDestination(destinationID string) error
}

type StrategyInfo struct {
    Mutex    sync.RWMutex
    Strategy UpstreamStrategy
}
func (s *StrategyInfo) GetNextDestination() (string, error) {

    s.Mutex.Lock()
    defer s.Mutex.Unlock()

    return s.Strategy.Next()
}

type DestinationManager struct {
    Mutex        sync.RWMutex
    Destinations map[string]*StrategyInfo
}

var DESTINATION_MANAGER = &DestinationManager{
    Destinations: make(map[string]*StrategyInfo),
}

func (dm *DestinationManager) GetStartInfo(upstreamID string) (*StrategyInfo, error) {
    dm.Mutex.RLock()
    defer dm.Mutex.RUnlock()

    strategyInfo, exists := dm.Destinations[upstreamID]
    if !exists {
        return nil, fmt.Errorf("strategy not found for upstream %s", upstreamID)
    }

    return strategyInfo, nil
}

//can implemnt this tah first write lock on the map to save dummy StartInfo
// then unlcokad ntehtehn anoteh write lock teh start info itlsef this makes it so that if 2 cononcurernt 2 req comes one get s write lockad n teh other
// will then wait for the other to instialize the the dummy state
func (dm *DestinationManager) SetStartInfo(upstreamID string, algorithm string, destinations []*models.UpstreamInstance) error {
    var strategy UpstreamStrategy

    switch algorithm {
    case "round_robin", "":
    	ids := make([]string, 0, len(destinations))
    
        for _, destination := range destinations {
            if destination.Active && destination.Healthy {
                ids = append(ids, destination.ID)
            }
        }
    
        strategy = &RoundRobinStrategy{
            DestinationIDs: ids,
            CurrentIndex:  0,
        }

    case "weighted_round_robin":
        weighted := &WeightedRoundRobinStrategy{
            CurrentWeights: make(map[string]int),
            Weights:        make(map[string]int),
            TotalWeight:    0,
        }
    
        for _, destination := range destinations {
        	if !destination.Active || !destination.Healthy || destination.Weight <= 0 {
                continue
            }
            weighted.Weights[destination.ID] = destination.Weight
            weighted.CurrentWeights[destination.ID] = 0
            weighted.TotalWeight += destination.Weight
        }
    
        strategy = weighted

    default:
        return fmt.Errorf("unsupported load balancing algorithm: %s", algorithm)
    }

    dm.Mutex.Lock()
    defer dm.Mutex.Unlock()

    dm.Destinations[upstreamID] = &StrategyInfo{
        Strategy:    strategy,
        Mutex:    sync.RWMutex{},
    }

    return nil
}

type RoundRobinStrategy struct {
    Mutex        sync.Mutex
    DestinationIDs []string
    CurrentIndex int
}

func (rr *RoundRobinStrategy) Next() (string, error) {
    rr.Mutex.Lock()
    defer rr.Mutex.Unlock()

    if len(rr.DestinationIDs) == 0 {
        return "", fmt.Errorf("no destinations available")
    }

    total := len(rr.DestinationIDs)

    destinationID := rr.DestinationIDs[rr.CurrentIndex%total]
    rr.CurrentIndex = (rr.CurrentIndex + 1) % total

    return destinationID, nil
}

func (rr *RoundRobinStrategy) AddDestination(destinationID string,weight int) error {
    rr.Mutex.Lock()
    defer rr.Mutex.Unlock()

    for _, id := range rr.DestinationIDs {
        if id == destinationID {
            return nil
        }
    }

    rr.DestinationIDs = append(rr.DestinationIDs, destinationID)
    return nil
}

func (rr *RoundRobinStrategy) RemoveDestination(destinationID string) error {
    rr.Mutex.Lock()
    defer rr.Mutex.Unlock()

    for i, id := range rr.DestinationIDs {
        if id == destinationID {
            rr.DestinationIDs = append(rr.DestinationIDs[:i], rr.DestinationIDs[i+1:]...)

            if len(rr.DestinationIDs) == 0 {
                rr.CurrentIndex = 0
            } else {
                rr.CurrentIndex %= len(rr.DestinationIDs)
            }

            return nil
        }
    }

    return nil
}

type WeightedRoundRobinStrategy struct {
    Mutex          sync.Mutex
    CurrentWeights map[string]int
    Weights        map[string]int
    TotalWeight    int
}

func (wrr *WeightedRoundRobinStrategy) Next() (string, error) {
    wrr.Mutex.Lock()
    defer wrr.Mutex.Unlock()

    if len(wrr.Weights) == 0 {
        return "", fmt.Errorf("no destinations available")
    }

    var selectedID string
    totalWeight := 0

    for id, weight := range wrr.Weights {
        if weight <= 0 {
            continue
        }

        wrr.CurrentWeights[id] += weight
        totalWeight += weight

        if selectedID == "" || wrr.CurrentWeights[id] > wrr.CurrentWeights[selectedID] {
            selectedID = id
        }
    }

    if selectedID == "" {
        return "", fmt.Errorf("no healthy destinations with positive weights")
    }

    wrr.CurrentWeights[selectedID] -= totalWeight

    return selectedID, nil
}

func (wrr *WeightedRoundRobinStrategy) AddDestination(destinationID string, weight int) error {
    if weight <= 0 {
        return fmt.Errorf("destination weight must be greater than zero")
    }

    wrr.Mutex.Lock()
    defer wrr.Mutex.Unlock()

    if _, exists := wrr.Weights[destinationID]; exists {
        return nil
    }

    wrr.Weights[destinationID] = weight
    wrr.CurrentWeights[destinationID] = 0
    wrr.TotalWeight += weight

    return nil
}

func (wrr *WeightedRoundRobinStrategy) RemoveDestination(destinationID string) error {
    wrr.Mutex.Lock()
    defer wrr.Mutex.Unlock()

    weight, exists := wrr.Weights[destinationID]
    if !exists {
        return nil
    }

    delete(wrr.Weights, destinationID)
    delete(wrr.CurrentWeights, destinationID)
    wrr.TotalWeight -= weight

    return nil
}