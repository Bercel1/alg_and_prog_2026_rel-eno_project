package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"

func StartRoutes(mux *http.ServeMux) {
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
	// mux.HandleFunc("PATCH /tables/{table_id}/columns/{col_id}/move", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(MoveCol))))

	// tasks
	mux.HandleFunc("GET /tables/{table_id}/columns/{col_id}/tasks", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(GetAllTasks))))
	mux.HandleFunc("POST /tables/{table_id}/columns/{col_id}/tasks", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(DoATask))))
	mux.HandleFunc("GET /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(GetATask)))))
	mux.HandleFunc("DELETE /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(DeleteTask)))))
	mux.HandleFunc("PATCH /tables/{table_id}/columns/{col_id}/tasks/{task_id}", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(PatchTask)))))
	// mux.HandleFunc("PATCH /tables/{table_id}/columns/{col_id}/tasks/{task_id}/move", MiddleWareLogger(MiddleWareCheckTableOwner(MiddleWareGetCol(MiddleWareGetTask(MoveTask)))))

	// others
	mux.HandleFunc("GET /status", MiddleWareLogger(GetStatus))
}
