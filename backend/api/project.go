package api

import (
	"backend/repo"
	"encoding/json"
	"fmt"
	"net/http"
)
type APIResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   string      `json:"error,omitempty"`
}

func SendSuccess(w http.ResponseWriter, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)

    json.NewEncoder(w).Encode(APIResponse{
        Success: true,
        Data:    data,
    })
}

func SendError(w http.ResponseWriter, status int, err error) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)

    json.NewEncoder(w).Encode(APIResponse{
        Success: false,
        Error:   err.Error(),
    })
}

func GetUpstreamsList(w http.ResponseWriter, r *http.Request) {
    upstreams, err := repo.GLOBAL_DB.UpstreamRepo.GetAllUpstreams(r.Context())
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    result := make([]GetUpstreamsListResponse, 0, len(upstreams))

    for _, upstream := range upstreams {
        result = append(result, GetUpstreamsListResponse{
            ID:   upstream.ID,
            Name: upstream.Name,
        })
    }

    SendSuccess(w, result)
}

func GetUpstreamByID(w http.ResponseWriter, r *http.Request) {
    var req GetUpstreamByIDRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    upstream, err := repo.GLOBAL_DB.UpstreamRepo.GetUpstreamByID(r.Context(), req.ID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, GetUpstreamByIDResponse{
        Upstream: *upstream,
    })
}

func DeleteUpstream(w http.ResponseWriter, r *http.Request) {
    var req DeleteUpstreamRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.ID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream ID is required"))
        return
    }

    if err := repo.GLOBAL_DB.RouteRepo.DeleteRoutesByUpstreamID(r.Context(), req.ID); err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    if err := repo.GLOBAL_DB.UpstreamRepo.DeleteUpstream(r.Context(), req.ID); err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, map[string]string{
        "message": "Upstream and its routes deleted successfully",
    })
}

func CreateUpstream(w http.ResponseWriter, r *http.Request) {
    var req CreateUpstreamRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.Name == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream name is required"))
        return
    }

    upstream, err := repo.GLOBAL_DB.UpstreamRepo.CreateUpstream(r.Context(), req.Name)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, GetUpstreamsListResponse{
        ID:   upstream.ID,
        Name: upstream.Name,
    })
}










