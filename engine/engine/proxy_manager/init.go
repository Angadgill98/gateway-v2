package proxymanager

import (
	"engine/models"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

type RouteContextKey string

const RoutePathKey RouteContextKey = "route_path"

type ProxyManager struct {
	Proxies map[string]*httputil.ReverseProxy
	Mutex   sync.RWMutex
}

func CreateReverseProxy(target *url.URL, transport *http.Transport) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)

			routePath, _ := pr.In.Context().Value(RoutePathKey).(string)
			pr.Out.URL.Path = routePath

			pr.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
		},
	}
}

func CreateTransport(Upstream *models.Upstream) *http.Transport {
	return &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		MaxConnsPerHost:     50,
		IdleConnTimeout:     90 * time.Second,
	}
}

func (pm *ProxyManager) SetReverseProxy(destination *models.UpstreamInstance) error {
    target, err := url.Parse(destination.URL)
    if err != nil {
        return fmt.Errorf("failed to parse destination URL: %w", err)
    }

    transport := &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 20,
        MaxConnsPerHost:     50,
        IdleConnTimeout:     90 * time.Second,
    }

    proxy := CreateReverseProxy(target, transport)

    pm.Mutex.Lock()
    defer pm.Mutex.Unlock()

    if pm.Proxies == nil {
        pm.Proxies = make(map[string]*httputil.ReverseProxy)
    }

    pm.Proxies[destination.ID] = proxy

    return nil
}

func (pm *ProxyManager) GetReverseProxy(destination *models.UpstreamInstance) (*httputil.ReverseProxy, error) {
    pm.Mutex.RLock()
    proxy, exists := pm.Proxies[destination.ID]
    pm.Mutex.RUnlock()

    if exists && proxy != nil {
        return proxy, nil
    }

    if err := pm.SetReverseProxy(destination); err != nil {
        return nil, err
    }

    pm.Mutex.RLock()
    proxy = pm.Proxies[destination.ID]
    pm.Mutex.RUnlock()

    if proxy == nil {
        return nil, fmt.Errorf("proxy not found for destination: %s", destination.ID)
    }

    return proxy, nil
}

func (pm *ProxyManager) RemoveReverseProxy(destination_id string) {
	pm.Mutex.Lock()
	defer pm.Mutex.Unlock()

	delete(pm.Proxies, destination_id)
}