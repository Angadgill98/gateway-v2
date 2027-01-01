package main

import (
	"backend/api"
	"backend/engine"
	"backend/repo"
	"log"
	"net/http"

	// "os"
	// "strconv"

	"github.com/joho/godotenv"
)

func main(){
	 err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }
	main_mux:=SetUpRoutes()
	if err := repo.InitDB(); err != nil {
    	log.Fatal(err)
	}

	err=engine.ConnectToEngine()
	if err!=nil{
		log.Fatal(err)
	}
	// redisAddr := os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT")
	// redisPassword := os.Getenv("REDIS_PASSWORD")
	
	// redisDB, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	// if err != nil {
 //    log.Fatal("Invalid REDIS_DB:", err)
	// }
	
	// repo.InitRedis(redisAddr, redisPassword, redisDB)

	log.Println("Server starting on :8080")
	
	if err := http.ListenAndServe(":8080", CORSMiddleware(main_mux)); err != nil {
    	log.Fatal("Server failed:", err)
	}
}


func SetUpRoutes()*http.ServeMux{
	main_mux:=http.NewServeMux();
 
	SetupApiRoutes(main_mux)
	// SetupLoginRoutes(main_mux)
	

	return main_mux
}

func SetupLoginRoutes(mux *http.ServeMux){
	login_mux:=http.NewServeMux()



	mux.Handle("/auth",http.StripPrefix("",login_mux))
}

func SetupApiRoutes(mux *http.ServeMux){
	Api:=http.NewServeMux();

	Api.HandleFunc("/get-upstreams-list", api.GetUpstreamsList)
    Api.HandleFunc("/get-upstream", api.GetUpstreamByID)
    Api.HandleFunc("/create-upstream", api.CreateUpstream)
    Api.HandleFunc("/delete-upstream", api.DeleteUpstream)
    Api.HandleFunc("/update-upstream-strat", api.UpdateUpstreamStrat)

    Api.HandleFunc("/get-all-destinations",api.GetAllDestinations)
    Api.HandleFunc("/add-destination", api.AddDestination)
    Api.HandleFunc("/delete-destination", api.DeleteDestination)
    Api.HandleFunc("/update-destination", api.UpdateDestination)
    
    Api.HandleFunc("/create-route",api.AddRoute)
    Api.HandleFunc("/get-route", api.GetRoute)
    Api.HandleFunc("/delete-route", api.DeleteRoute)
    Api.HandleFunc("/update-route", api.UpdateRoute)
    
    
    SetUpEngineRoutes(Api)
    
    
	mux.Handle("/api/",http.StripPrefix("/api", Api))
}

func SetUpEngineRoutes(mux *http.ServeMux){

	mux.HandleFunc("/send_event",api.SendEvent)


}

func CORSMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }

        next.ServeHTTP(w, r)
    })
}