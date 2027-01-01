package models

import (
	"io"
	"net/http"
	"net/url"
	"time"
)


type Upstream struct {
    ID              string               `json:"id"`
    Name            string               `json:"name"`
    DestinationIDs   []string             `json:"destination_ids"`
    RouteIDs         []string             `json:"route_ids"`
    LoadBalancing    LoadBalancingOptions `json:"load_balancing"`
}

type UpstreamInstance struct {
    ID                  string `json:"id"`
    UpstreamID          string `json:"upstream_id"`
    URL                 string `json:"url"`
    Weight              int    `json:"weight"`
    Healthy             bool   `json:"healthy"`
    Active              bool   `json:"active"`
    HealthCheckRoute    string `json:"health_check_route"`
    HealthCheckInterval int    `json:"health_check_interval"`
}

type LoadBalancingOptions struct {
    Algorithm string `json:"algorithm"`
}

type Route struct {
    RouteID    string   `json:"route_id"`
    UpstreamID string   `json:"upstream_id"`
    RouteName  string   `json:"route_name"`
    Path       string   `json:"path"`
    Methods    []string `json:"methods"`
    Opts       RouteOptions   `json:"opts"`
}

type RouteOptions struct {
    Matching       MatchingOptions       `json:"matching"`
    Authentication AuthenticationOptions `json:"authentication"`
    RateLimit      RateLimitOptions      `json:"rate_limit"`
    CORS           CORSOptions           `json:"cors"`
    // IPFilter       IPFilterOptions       `json:"ip_filter"`
    // Request        RequestOptions        `json:"request"`
    // Response       ResponseOptions       `json:"response"`
}
type MatchingOptions struct {
    Type string `json:"type"` // exact, prefix, wildcard
}

type AuthenticationOptions struct {
    Enabled        bool   `json:"enabled"`
    Type           string `json:"type"`
    Header         string `json:"header"`
    JWT_Config     Jwt_config `json:"jwt_config,omitempty"`
    API_Key_Config API_key_config `json:"api_key_config,omitempty"`
}

type Jwt_config struct {
    Key string `json:"key"`
}

type API_key_config struct {
    Key string `json:"key"`
}

type CORSOptions struct {
    Enabled          bool     `json:"enabled"`
    AllowedOrigins   []string `json:"allowed_origins"`
    AllowedMethods   []string `json:"allowed_methods"`
    AllowedHeaders   []string `json:"allowed_headers"`
    AllowCredentials bool     `json:"allow_credentials"`
}


type RateLimitOptions struct {
    Enabled    bool    `json:"enabled"`
    Capacity   int     `json:"capacity"`
    RefillRate float64 `json:"refill_rate"`
    Identifier string  `json:"identifier"`
}

type TokenBucket struct {
    Capacity   float64
    Current    float64
    RefillRate float64
    LastRefill time.Time
}


type ReqInfo struct {
    UpstreamName string
    Route        string
    Method       string
    Query        url.Values
    Headers      http.Header
    Body         io.ReadCloser
}





























