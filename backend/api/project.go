package api

import (
	"backend/engine"
	"backend/repo"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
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
        "message": "Upstream, destinations and routes deleted successfully",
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

func UpdateUpstreamStrat(w http.ResponseWriter, r *http.Request) {
    var req UpdateUpstreamStratRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" || req.Algorithm == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id and algorithm are required"))
        return
    }

    if req.Algorithm != "round_robin" && req.Algorithm != "weighted_round_robin" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("invalid algorithm: supported algorithms are round-robin and weighted-round-robin"))
        return
    }
    
    _, err := repo.GLOBAL_DB.UpstreamRepo.UpdateUpstreamStrat(r.Context(), req.UpstreamID, req.Algorithm)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, map[string]string{
        "message": "upstream strategy updated successfully",
    })
}

func AddDestination(w http.ResponseWriter, r *http.Request) {
    var req AddDestinationRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id is required"))
        return
    }

    if strings.TrimSpace(req.Destination.URL) == "" ||
        strings.TrimSpace(req.Destination.HealthCheckRoute) == "" ||
        req.Destination.Weight <= 0 ||
        req.Destination.HealthCheckInterval <= 0 {
        SendError(w, http.StatusBadRequest, fmt.Errorf("all destination fields are required and must be valid"))
        return
    }

    destination, err := repo.GLOBAL_DB.DestinationRepo.CreateDestination(r.Context(), req.UpstreamID, req.Destination)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, destination)
}

func DeleteDestination(w http.ResponseWriter, r *http.Request) {
    var req DeleteDestinationRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" || req.DestinationID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id and destination_id are required"))
        return
    }

    err := repo.GLOBAL_DB.DestinationRepo.DeleteDestination(r.Context(), req.UpstreamID, req.DestinationID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, nil)
}

func UpdateDestination(w http.ResponseWriter, r *http.Request) {
    var req UpdateDestinationRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" || req.Destination.ID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id and destination id are required"))
        return
    }

    if strings.TrimSpace(req.Destination.URL) == "" ||
        strings.TrimSpace(req.Destination.HealthCheckRoute) == "" ||
        req.Destination.Weight <= 0 ||
        req.Destination.HealthCheckInterval <= 0 {
        SendError(w, http.StatusBadRequest, fmt.Errorf("destination fields are invalid"))
        return
    }

    destination, err := repo.GLOBAL_DB.DestinationRepo.UpdateDestination(r.Context(), req.UpstreamID, req.Destination)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, destination)
}

func GetDestinationByID(w http.ResponseWriter, r *http.Request) {
    var req GetDestinationByIDRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.DestinationID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("destination_id is required"))
        return
    }

    destination, err := repo.GLOBAL_DB.DestinationRepo.GetDestinationByID(r.Context(), req.DestinationID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, destination)
}

func GetAllDestinations(w http.ResponseWriter, r *http.Request) {
    var req GetAllDestinationsRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id is required"))
        return
    }

    destinations, err := repo.GLOBAL_DB.DestinationRepo.GetDestinationsByUpstreamID(r.Context(), req.UpstreamID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, destinations)
}

func AddRoute(w http.ResponseWriter, r *http.Request) {
    var req AddRouteRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id is required"))
        return
    }

    if strings.TrimSpace(req.Route.RouteName) == "" ||
        strings.TrimSpace(req.Route.Path) == "" ||
        len(req.Route.Methods) == 0 {
        SendError(w, http.StatusBadRequest, fmt.Errorf("route name, path and methods are required"))
        return
    }

    req.Route.UpstreamID = req.UpstreamID

    route, err := repo.GLOBAL_DB.RouteRepo.CreateRoute(
        r.Context(),
        req.UpstreamID,
        req.Route.RouteName,
        req.Route.Path,
        req.Route.Methods,
        req.Route.Opts,
    )
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    err = repo.GLOBAL_DB.UpstreamRepo.RegisterRoute(r.Context(), route.UpstreamID, route.RouteID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, route.RouteID)
}

func GetRoute(w http.ResponseWriter, r *http.Request) {
    var req GetRouteRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.RouteID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("route_id is required"))
        return
    }

    route, err := repo.GLOBAL_DB.RouteRepo.GetRouteByID(r.Context(), req.RouteID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, route)
}

func GetAllRoutes(w http.ResponseWriter, r *http.Request) {
    var req GetAllRoutesRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id is required"))
        return
    }

    routes, err := repo.GLOBAL_DB.RouteRepo.GetRoutesByUpstreamID(r.Context(), req.UpstreamID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, routes)
}

func DeleteRoute(w http.ResponseWriter, r *http.Request) {
    var req DeleteRouteRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" || req.RouteID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id and route_id are required"))
        return
    }

    err := repo.GLOBAL_DB.RouteRepo.DeleteRoute(r.Context(), req.RouteID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    err = repo.GLOBAL_DB.UpstreamRepo.UnregisterRoute(r.Context(), req.UpstreamID, req.RouteID)
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, nil)
}

func UpdateRoute(w http.ResponseWriter, r *http.Request) {
    var req UpdateRouteRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }

    if req.UpstreamID == "" || req.Route.RouteID == "" {
        SendError(w, http.StatusBadRequest, fmt.Errorf("upstream_id and route_id are required"))
        return
    }

    if req.Route.UpstreamID != "" && req.Route.UpstreamID != req.UpstreamID {
        SendError(w, http.StatusBadRequest, fmt.Errorf("route upstream_id does not match"))
        return
    }

    req.Route.UpstreamID = req.UpstreamID

    route, err := repo.GLOBAL_DB.RouteRepo.UpdateRoute(
        r.Context(),
        req.Route.RouteID,
        req.UpstreamID,
        req.Route.RouteName,
        req.Route.Path,
        req.Route.Methods,
        req.Route.Opts,
    )
    if err != nil {
        SendError(w, http.StatusInternalServerError, err)
        return
    }

    SendSuccess(w, route)
}





func SendEvent(w http.ResponseWriter, r *http.Request) {
    if engine.GLOBAL_ENGINE == nil {
        http.Error(w, "Engine not initialized", http.StatusInternalServerError)
        return
    }

    target, err :=url.Parse(engine.GLOBAL_ENGINE.URL)
    if err != nil {
        http.Error(w, "Invalid engine URL", http.StatusInternalServerError)
        return
    }

    proxy := httputil.NewSingleHostReverseProxy(target)

    originalDirector := proxy.Director
    proxy.Director = func(req *http.Request) {
        originalDirector(req)
        req.URL.Path = "/send-event"
        req.Host = target.Host
    }

    proxy.ServeHTTP(w, r)
}