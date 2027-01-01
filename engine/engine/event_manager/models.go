package eventmanager

import "engine/models"









type EventType string

const (
    Created EventType = "created"
    Updated EventType = "updated"
    Deleted EventType = "deleted"
)

type EventCategory string

const (
    DestinationEventCATEGORY EventCategory = "destination"
)


type RuntimeEvent struct {
    Category         EventCategory     `json:"category"`
    DestinationEvent *DestinationEvent `json:"destination_event,omitempty"`
}


type DestinationEvent struct {
    Type        EventType                 `json:"type"`
    CreateEvent *DestinationCreateEvent   `json:"create_event,omitempty"`
    UpdateEvent *DestinationUpdateEvent   `json:"update_event,omitempty"`
    DeleteEvent *DestinationDeleteEvent   `json:"delete_event,omitempty"`
}

type DestinationCreateEvent struct {
    DestinationId string `json:"destination_id"`
}

type DestinationUpdateEvent struct {
    Old *models.UpstreamInstance `json:"old"`
    New *models.UpstreamInstance `json:"new"`
}

type DestinationDeleteEvent struct {
    DestinationID string `json:"destination_id"`
    UpstreamID    string `json:"upstream_id"`
}
