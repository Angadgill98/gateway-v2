package pipeline

import (
	"backend/models"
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

func CreateTransport(upstream *models.Upstream) *http.Transport {
	return &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		MaxConnsPerHost:     50,
		IdleConnTimeout:     90 * time.Second,
	}
}

func (pm *ProxyManager) SetReverseProxy(upstream *models.Upstream) error {
	target, err := url.Parse(upstream.URL)
	if err != nil {
		return err
	}

	transport := CreateTransport(upstream)
	proxy := CreateReverseProxy(target, transport)

	pm.Mutex.Lock()
	defer pm.Mutex.Unlock()

	if pm.Proxies == nil {
		pm.Proxies = make(map[string]*httputil.ReverseProxy)
	}

	pm.Proxies[upstream.ID] = proxy

	return nil
}

func (pm *ProxyManager) GetReverseProxy(upstream *models.Upstream) (*httputil.ReverseProxy, error) {
	pm.Mutex.RLock()
	proxy, ok := pm.Proxies[upstream.ID]
	pm.Mutex.RUnlock()

	if !ok {
		if err := pm.SetReverseProxy(upstream); err != nil {
			return nil, err
		}

		pm.Mutex.RLock()
		proxy = pm.Proxies[upstream.ID]
		pm.Mutex.RUnlock()
	}

	if proxy == nil {
		return nil, fmt.Errorf("proxy not found for upstream: %s", upstream.Name)
	}

	return proxy, nil
}