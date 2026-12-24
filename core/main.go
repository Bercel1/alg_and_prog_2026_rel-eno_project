//#####################
//####  Core v3.4  ####
//#####################

package main

import "net/http"

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tables", GetAllTables)
	mux.HandleFunc("POST /tables", DoATable)
	mux.HandleFunc("GET /tables/{table_id}", MiddleWareCheckTableOwner(GetTable))
	mux.HandleFunc("DELETE /tables/{table_id}", MiddleWareCheckTableOwner(DeleteTable))
	mux.HandleFunc("PATCH /tables/{table_id}", MiddleWareCheckTableOwner(RenameTable))
	// mux.HandleFunc("POST /tables/{table_id}/tasks", DoATask)

	http.ListenAndServe(":8080", mux)
	
	
}
