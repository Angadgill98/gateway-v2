package api

import "backend/models"


type GetUpstreamsListResponse struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}

type GetUpstreamByIDRequest struct {
    ID string `json:"id"`
}

type GetUpstreamByIDResponse struct {
    Upstream models.Upstream `json:"upstream"`
}

type DeleteUpstreamRequest struct {
    ID string `json:"id"`
}


type CreateUpstreamRequest struct {
    Name string `json:"name"`
}


type UpdateUpstreamStratRequest struct {
    UpstreamID string `json:"upstream_id"`
    Algorithm  string `json:"algorithm"`
}

type AddDestinationRequest struct {
    UpstreamID  string           `json:"upstream_id"`
    Destination models.UpstreamInstance `json:"destination"`
}

type DeleteDestinationRequest struct {
    UpstreamID     string `json:"upstream_id"`
    DestinationID  string `json:"destination_id"`
}

type UpdateDestinationRequest struct {
    UpstreamID  string                  `json:"upstream_id"`
    Destination models.UpstreamInstance `json:"destination"`
}

