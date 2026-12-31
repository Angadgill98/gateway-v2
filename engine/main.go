package main

import (
	"engine/engine/repo"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)


func main(){
 err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

   	redisAddr := os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	
	redisDB, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil {
       log.Fatal("Invalid REDIS_DB:", err)
	}
	
	repo.InitRedis(redisAddr, redisPassword, redisDB)

	// log.Println("Engine starting on :8081")
	
	// if err := http.ListenAndServe(":8081", CORSMiddleware(main_mux)); err != nil {
 //    	log.Fatal("Server failed:", err)
	// }

}