//#####################
//####  Core v3.3  ####
//#####################

package main

import "net/http"

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tables", GetAllTables)
	mux.HandleFunc("POST /tables", DoATable)
	mux.HandleFunc("GET /tables/{table_id}", GetTable)

	http.ListenAndServe(":8080", mux)
	
	
}
