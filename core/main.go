//#####################
//####  Core v3.6  ####
//#####################

package main

import "net/http"

func main(){
	mux := http.NewServeMux()

	// tables
	mux.HandleFunc("GET /tables", GetAllTables)
	mux.HandleFunc("POST /tables", DoATable)
	mux.HandleFunc("GET /tables/{table_id}", MiddleWareCheckTableOwner(GetTable))
	mux.HandleFunc("DELETE /tables/{table_id}", MiddleWareCheckTableOwner(DeleteTable))
	mux.HandleFunc("PATCH /tables/{table_id}", MiddleWareCheckTableOwner(RenameTable))
	
	// cols 
	mux.HandleFunc("GET /tables/{table_id}/collums", MiddleWareCheckTableOwner(GetAllCols))
	mux.HandleFunc("POST /tables/{table_id}/collums", MiddleWareCheckTableOwner(DoACol))
	mux.HandleFunc("GET /tables/{table_id}/collums/{col_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(GetACol)))
	mux.HandleFunc("DELETE /tables/{table_id}/collums/{col_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(DeleteCol)))
	mux.HandleFunc("PATCH /tables/{table_id}/collums/{col_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(RanameCol)))

	// mux.HandleFunc("POST /tables/{table_id}/tasks", DoATask)

	http.ListenAndServe(":8080", mux)
	
	
}
