package pipeline

import (
	"backend/models"
	"context"
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)



func VerifyIncomingReq(ctx *context.Context,req_info *models.ReqInfo,upstream *models.Upstream, ups_route *models.Route)error{

    

	return nil
}

func RouteAuthentication(req_info models.ReqInfo, ups_route *models.Route) error {
    if !ups_route.Opts.Authentication.Enabled {
        return nil
    }

    switch ups_route.Opts.Authentication.Type {
    case "jwt":
        return JWTAuthentication(req_info, ups_route)
    case "api_key":
        return APIKeyAuthentication(req_info, ups_route)
    default:
        return fmt.Errorf("unsupported authentication type: %s", ups_route.Opts.Authentication.Type)
    }
}

func JWTAuthentication(req_info models.ReqInfo, ups_route *models.Route) error {
    tokenString := req_info.Headers.Get(ups_route.Opts.Authentication.Header)
    secretKey := ups_route.Opts.Authentication.JWT_Config.Key

    if tokenString == "" {
        return fmt.Errorf("missing JWT token")
    }

    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if token.Method != jwt.SigningMethodHS256 {
            return nil, fmt.Errorf("unexpected signing method")
        }

        return []byte(secretKey), nil
    })

    if err != nil {
        return fmt.Errorf("JWT validation failed: %w", err)
    }

    if !token.Valid {
        return fmt.Errorf("invalid JWT token")
    }

    return nil
}

func APIKeyAuthentication(req_info models.ReqInfo, ups_route *models.Route) error {
    providedKey := req_info.Headers.Get(ups_route.Opts.Authentication.Header)
    configuredKey := ups_route.Opts.Authentication.API_Key_Config.Key

    if providedKey == "" || providedKey != configuredKey {
        return fmt.Errorf("invalid API key")
    }

    return nil
}




func CORS_Verification(req_info models.ReqInfo, ups_route *models.Route) error {
    cors := ups_route.Opts.CORS

    if !cors.Enabled {
        return nil
    }

    if err := ValidateCORSOrigin(req_info, cors); err != nil {
        return err
    }

    if err := ValidateCORSMethod(req_info, cors); err != nil {
        return err
    }

    if err := ValidateCORSHeaders(req_info, cors); err != nil {
        return err
    }

    return nil
}

func ValidateCORSOrigin(req_info models.ReqInfo, cors models.CORSOptions) error {
    origin := req_info.Headers.Get("Origin")

    for _, allowedOrigin := range cors.AllowedOrigins {
        if allowedOrigin == "*" || allowedOrigin == origin {
            return nil
        }
    }

    return fmt.Errorf("CORS origin not allowed: %s", origin)
}

func ValidateCORSMethod(req_info models.ReqInfo, cors models.CORSOptions) error {
    for _, allowedMethod := range cors.AllowedMethods {
        if allowedMethod == req_info.Method {
            return nil
        }
    }

    return fmt.Errorf("CORS method not allowed: %s", req_info.Method)
}

func ValidateCORSHeaders(req_info models.ReqInfo, cors models.CORSOptions) error {
    for header := range req_info.Headers {
        allowed := false

        for _, allowedHeader := range cors.AllowedHeaders {
            if strings.EqualFold(header, allowedHeader) {
                allowed = true
                break
            }
        }

        if !allowed {
            return fmt.Errorf("CORS header not allowed: %s", header)
        }
    }

    return nil
}





