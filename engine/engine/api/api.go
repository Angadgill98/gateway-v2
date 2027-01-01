package api

import (
	"encoding/json"
	eventmanager "engine/engine/event_manager"
	"net/http"
)




func SetupApiRoutes(mux *http.ServeMux){
	// Api:=http.NewServeMux();




	mux.HandleFunc("/send-event",HandleEvent)

}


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



func HandleEvent(w http.ResponseWriter, r *http.Request) {
	var event eventmanager.RuntimeEvent
	
    if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
        SendError(w, http.StatusBadRequest, err)
        return
    }
	
    defer r.Body.Close()

    eventmanager.HandleEvent(&event)

    SendSuccess(w, "Event received and processed successfully")
}
