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
