package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

//######################
//####  Core v3.13  ####
//######################

import "net/http"
import "fmt"
import "os"

func main(){
	mux := http.NewServeMux()

	// tables
	mux.HandleFunc("GET /tables", MiddleWareLogger(GetAllTables))
	mux.HandleFunc("POST /tables", MiddleWareLogger(DoATable))
	mux.HandleFunc("GET /tables/{table_id}", MiddleWareLogger(MiddleWareCheckTableOwner(GetTable)))
	mux.HandleFunc("DELETE /tables/{table_id}", MiddleWareLogger(MiddleWareCheckTableOwner(DeleteTable)))
	mux.HandleFunc("PATCH /tables/{table_id}", MiddleWareLogger(MiddleWareCheckTableOwner(RenameTable)))
	
	// cols 
	mux.HandleFunc("GET /tables/{table_id}/columns", MiddleWareLogger(MiddleWareCheckTableOwner(GetAllCols)))
	mux.HandleFunc("POST /tables/{table_id}/columns", MiddleWareLogger(MiddleWareCheckTableOwner(DoACol)))
	mux.HandleFunc("GET /tables/{table_id}/columns/{col_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(GetACol))))
	mux.HandleFunc("DELETE /tables/{table_id}/columns/{col_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(DeleteCol))))
	mux.HandleFunc("PATCH /tables/{table_id}/columns/{col_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(RenameCol))))

	// tasks 
	mux.HandleFunc("GET /tables/{table_id}/columns/{col_id}/tasks", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(GetAllTasks))))
	mux.HandleFunc("POST /tables/{table_id}/columns/{col_id}/tasks", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(DoATask))))
	mux.HandleFunc("GET /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(GetATask)))))
	mux.HandleFunc("DELETE /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(DeleteTask)))))
	mux.HandleFunc("PATCH /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(PatchTask)))))
	
	// others
	mux.HandleFunc("GET /status", MiddleWareLogger(GetStatus))


	fmt.Println("Server starting on :8080")
	err := http.ListenAndServe(":8080", mux)
	
	if err != nil{
		fmt.Printf("Failed to start server: %v\n", err)
		os.Exit(1)
	}
	
	
}
