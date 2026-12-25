package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"
import "strconv"
import "context"

type ContextKey Column
const ContextKeyTable ContextKey = "table"
const ContextKeyCol ContextKey = "col"
const ContextKeyTask ContextKey = "task"

func GetUserID(r *http.Request) int{
	idStr := r.Header.Get("X-ID")
    id, _ := strconv.Atoi(idStr)
    return id
}

func MiddleWareCheckTableOwner(next http.HandlerFunc) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
        tableID, err := strconv.Atoi(r.PathValue("table_id"))
		
		if err != nil {
			http.Error(w, "Bad ID", 400)
			return
		}
		
		table := Tables[tableID]
		
		if table == nil || table.User_id != GetUserID(r){
			http.Error(w, "Not found", 404)
			return
		}
		
		ctx := context.WithValue(r.Context(), ContextKeyTable, table)
		
		newReq := r.WithContext(ctx)
		
		next(w, newReq)
	}
}

func MiddleWareGetCol(next http.HandlerFunc) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		table := r.Context().Value(ContextKeyTable).(*Table)
		
		colId, err := strconv.Atoi(r.PathValue("col_id"))
		
		if err != nil {
			http.Error(w, "Bad ID", 400)
			return
		}
			
		if colId >= len(table.Cols){
			http.Error(w, "Bad ID", 400)
			return
		}
		
		col := table.Cols[colId]
		
		ctx := context.WithValue(r.Context(), ContextKeyCol, col)
		
		newReq := r.WithContext(ctx)
		next(w, newReq)
	}
}

func MiddleWareGetTask(next http.HandlerFunc) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		col := r.Context().Value(ContextKeyCol).(*Column)
		
		taskId, err := strconv.Atoi(r.PathValue("task_id"))
		
		if err != nil {
			http.Error(w, "Bad ID", 400)
			return
		}
			
		if taskId >= len(col.Tasks){
			http.Error(w, "Bad ID", 400)
			return
		}
		
		task := col.Tasks[taskId]
		
		ctx := context.WithValue(r.Context(), ContextKeyTask, task)
		
		newReq := r.WithContext(ctx)
		next(w, newReq)	
	}
}