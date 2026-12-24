package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"
import "encoding/json"
import "strconv"

type ContextKey string
const ContextKeyTable ContextKey = "table"
const ContextKeyCol ContextKey = "col"

func GetUserID(r *http.Request) int{
	idStr := r.Header.Get("X-ID")
    id, _ := strconv.Atoi(idStr)
    return id
}

func GetAllTables(w http.ResponseWriter, r *http.Request){

	res := []*Table{}
	
	for _, table := range Tables{
		if table.User_id == GetUserID(r){
			res = append(res, table)
		}
	}
	
	json.NewEncoder(w).Encode(res)
}

func DoATable(w http.ResponseWriter, r *http.Request){
	var req CreateTableRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	table := NewTable(GetUserID(r), req.TableName)
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(table)
}

func GetTable(w http.ResponseWriter, r *http.Request){	
	table := r.Context().Value(ContextKeyTable).(*Table)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}

func DeleteTable(w http.ResponseWriter, r *http.Request){
	table := r.Context().Value(ContextKeyTable).(*Table)
	
	delete(Tables, table.Id)
	w.WriteHeader(http.StatusNoContent)
}

func RenameTable(w http.ResponseWriter, r *http.Request){
	table := r.Context().Value(ContextKeyTable).(*Table)
	
	var req RenameTableRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	if req.TableName != nil{
		table.Name = *req.TableName
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}

func GetAllCols(w http.ResponseWriter, r *http.Request){
	table := r.Context().Value(ContextKeyTable).(*Table)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table.Cols)
}

func DoACol(w http.ResponseWriter, r *http.Request){
	table := r.Context().Value(ContextKeyTable).(*Table)
	
	var req CreateCollumRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	col := NewCollum(req.ColName)
	table.Cols = append(table.Cols, col)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col)
}

func GetACol(w http.ResponseWriter, r *http.Request){
	col := r.Context().Value(ContextKeyCol).(*Collum)
	

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col)
}

func DeleteCol(w http.ResponseWriter, r *http.Request){
	table := r.Context().Value(ContextKeyTable).(*Table)
	col := r.Context().Value(ContextKeyCol).(*Collum)
	
	var colId int
	
	for i := 0; i < len(table.Cols); i ++{
		if table.Cols[i] == col{
			colId = i
		}
	}
	table.Cols = append(table.Cols[:colId], table.Cols[colId+1:]...)
	w.WriteHeader(204)
}

func RanameCol(w http.ResponseWriter, r *http.Request){	
	var req RenameCollumRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	col := r.Context().Value(ContextKeyCol).(*Collum)
	
	if req.ColName != nil{
		col.Name = *req.ColName
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col)
}

func GetAllTasks(w http.ResponseWriter, r *http.Request){
	col := r.Context().Value(ContextKeyCol).(*Collum)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col.Tasks)
}

func DoATask(w http.ResponseWriter, r *http.Request){
	var req CreateTaskRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	col := r.Context().Value(ContextKeyCol).(*Collum)
	
	if req.TaskDescription == nil{
		*req.TaskDescription = ""
	}
	
	task := NewTask(req.TaskName, *req.TaskDescription)
	
	col.Tasks = append(col.Tasks, task)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}