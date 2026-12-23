//#####################
//####  Core v3.2  ####
//#####################

package main

import "net/http"

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tables", GetAllTables)
	mux.HandleFunc("POST /tables", DoATable)

	http.ListenAndServe(":8080", mux)
	
	
}
