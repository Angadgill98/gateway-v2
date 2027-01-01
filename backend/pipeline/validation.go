package pipeline

// import (
// 	"backend/models"
// 	"backend/route"
// 	"backend/upstream"
// 	"context"
// 	"fmt"
// )





// func ValidateIncomeingReq(ctx context.Context,req_info models.ReqInfo)error{
// 	upstream,err:=upstream.GetUpstream(ctx,req_info.UpstreamName)
// 	if err != nil {
//         return fmt.Errorf("upstream not found for %q: %w", req_info.UpstreamName, err)
//     }

//     ups_route,err:=route.GetRoute(ctx,upstream.Name,upstream.ID,req_info.Route)
//     if err != nil {
//         return fmt.Errorf("upstream route not found for %q %q: %w", req_info.UpstreamName,req_info.Route, err)
//     }

//     methodAllowed := false
    
//     for _, method := range ups_route.Methods {
//         if method == req_info.Method {
//             methodAllowed = true
//             break
//         }
//     }

//     if !methodAllowed {
//         return fmt.Errorf("method %q not allowed for route %q", req_info.Method, req_info.Route)
//     }
    
//     return nil
// }
