package pipeline

import (
	"backend/models"
	"context"
	"net/http"
	"strings"
)


func StartReqPipeLine(w http.ResponseWriter, r *http.Request) {
	reqInfo := ExtractReqInfo(r)
	ctx:=r.Context();
	ValidateIncomeingReq(ctx,reqInfo)
}

func ExtractReqInfo(r *http.Request) models.ReqInfo {
    upstreamName, route := ExtractPathInfo(r.URL.Path)

    return models.ReqInfo{
        UpstreamName: upstreamName,
        Route:        route,
        Method:       r.Method,
        Query:        r.URL.Query(),
        Headers:      r.Header,
        Body:         r.Body,
    }
}

func ExtractPathInfo(path string) (string, string) {
    parts := strings.SplitN(strings.TrimPrefix(path, "/"), "/", 2)

    upstreamName := parts[0]
    routePath := ""

    if len(parts) > 1 {
        routePath = "/" + parts[1]
    }

    return upstreamName, routePath
}


func SendReq(req_info *models.ReqInfo, upstream models.Upstream, pm *ProxyManager, w http.ResponseWriter, r *http.Request) {
	proxy, err := pm.GetReverseProxy(&upstream)
	if err != nil {
		http.Error(w, "Failed to get reverse proxy", http.StatusBadGateway)
		return
	}

	ctx := context.WithValue(r.Context(), RoutePathKey, req_info.Route)//replace route by using REWRITE function when it sned the req
	r = r.WithContext(ctx)

	proxy.ServeHTTP(w, r)
}