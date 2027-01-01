package main

import (
	"engine/engine/api"
	"engine/engine/repo"
	"log"
	"net/http"
	"os"
	"strconv"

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

   	redisAddr := os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	
	redisDB, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil {
       log.Fatal("Invalid REDIS_DB:", err)
	}
	
	repo.InitRedis(redisAddr, redisPassword, redisDB)

	log.Println("Engine starting on :8081")
	
	// if err := http.ListenAndServe(":8081", CORSMiddleware(main_mux)); err != nil {
 //    	log.Fatal("Server failed:", err)
	// }

	if err := http.ListenAndServe(":8081", main_mux); err != nil {
    log.Fatal("Server failed:", err)
	}
}

func SetUpRoutes()*http.ServeMux{
	main_mux:=http.NewServeMux();
	main_mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
	})
 
	// SetupApiRoutes(main_mux)
	// SetupLoginRoutes(main_mux)

	api.SetupApiRoutes(main_mux)

	return main_mux
}


// func CORSMiddleware(next http.Handler) http.Handler {
//     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//         origin := r.Header.Get("Origin")

//         if origin == os.Getenv("FRONTEND_URL") {
//             w.Header().Set("Access-Control-Allow-Origin", origin)
//             w.Header().Set("Vary", "Origin")
//             w.Header().Set("Access-Control-Allow-Credentials", "true")
//         }

//         w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
//         w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

//         if r.Method == http.MethodOptions {
//             w.WriteHeader(http.StatusNoContent)
//             return
//         }

//         next.ServeHTTP(w, r)
//     })
// }