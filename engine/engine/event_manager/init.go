package eventmanager

import (
	destinationmanager "engine/engine/destination_manager"
	healthchecker "engine/engine/health_checker"
	proxymanager "engine/engine/proxy_manager"
)




type EventManager struct {
    HealthManager      *healthchecker.HealthManager
    DestinationManager *destinationmanager.DestinationManager
    ProxyManager       *proxymanager.ProxyManager
}

var EVENT_MANAGER *EventManager
func InitEventManager(healthManager *healthchecker.HealthManager,destinationManager *destinationmanager.DestinationManager,proxyManager *proxymanager.ProxyManager,) {
    EVENT_MANAGER = &EventManager{
        HealthManager:      healthManager,
        DestinationManager: destinationManager,
        ProxyManager:       proxyManager,
    }
}









func HandleEvent(event *RuntimeEvent) {
    switch event.Category {
    case DestinationEventCATEGORY:
        HandleDestinationCategory(event)
    }
}

func HandleDestinationCategory(event *RuntimeEvent) {
    if event == nil || event.DestinationEvent == nil {
        return
    }

    if EVENT_MANAGER == nil || EVENT_MANAGER.DestinationManager == nil {
        return
    }

    switch event.DestinationEvent.Type {
    case Created:
        if event.DestinationEvent.CreateEvent == nil {
            return
        }

        EVENT_MANAGER.CreateDestination(
            event.DestinationEvent.CreateEvent.DestinationId,
        )

    case Updated:
        if event.DestinationEvent.UpdateEvent == nil {
            return
        }

        EVENT_MANAGER.UpdateDestination(
            event.DestinationEvent.UpdateEvent.Old,
            event.DestinationEvent.UpdateEvent.New,
        )

    case Deleted:
        if event.DestinationEvent.DeleteEvent == nil {
            return
        }

        EVENT_MANAGER.DeleteDestination(
            event.DestinationEvent.DeleteEvent.UpstreamID,
            event.DestinationEvent.DeleteEvent.DestinationID,
        )
    }
}