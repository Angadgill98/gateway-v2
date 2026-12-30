package main

import "net/http"

func main(){
	
}


func SetUpRoutes()*http.ServeMux{
	main_mux:=http.NewServeMux();

	SetupLoginRoutes(main_mux)
	

	return main_mux
}

func SetupLoginRoutes(mux *http.ServeMux){
	login_mux:=http.NewServeMux()



	mux.Handle("/auth",http.StripPrefix("",login_mux))
}

func SetupApiRoutes(mux *http.ServeMux){
	api:=http.NewServeMux();

	api.HandleFunc("/")

	mux.Handle("/auth",api)
}