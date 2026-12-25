package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

//######################
//####  Core v3.10  ####
//######################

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
	mux.HandleFunc("GET /tables/{table_id}/columns", MiddleWareCheckTableOwner(GetAllCols))
	mux.HandleFunc("POST /tables/{table_id}/columns", MiddleWareCheckTableOwner(DoACol))
	mux.HandleFunc("GET /tables/{table_id}/columns/{col_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(GetACol)))
	mux.HandleFunc("DELETE /tables/{table_id}/columns/{col_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(DeleteCol)))
	mux.HandleFunc("PATCH /tables/{table_id}/columns/{col_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(RenameCol)))

	//tasks 
	mux.HandleFunc("GET /tables/{table_id}/columns/{col_id}/tasks", MiddleWareCheckTableOwner(MiddleWareGetCol(GetAllTasks)))
	mux.HandleFunc("POST /tables/{table_id}/columns/{col_id}/tasks", MiddleWareCheckTableOwner(MiddleWareGetCol(DoATask)))
	mux.HandleFunc("GET /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(GetATask))))
	mux.HandleFunc("DELETE /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(DeleteTask))))
	mux.HandleFunc("PATCH /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(PatchTask))))
	
	//others
	mux.HandleFunc("GET /status", GetStatus)

	http.ListenAndServe(":8080", mux)
	
	
}
