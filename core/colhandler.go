package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"
import "encoding/json"
import "strconv"

func GetAllCols(w http.ResponseWriter, r *http.Request){
	table := r.Context().Value(ContextKeyTable).(*Table)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table.Cols)
}

func DoACol(w http.ResponseWriter, r *http.Request){
	table := r.Context().Value(ContextKeyTable).(*Table)
	
	var req CreateColumnRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	col := NewColumn(req.ColName)
	table.Cols = append(table.Cols, col)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col)
}

func GetACol(w http.ResponseWriter, r *http.Request){
	col := r.Context().Value(ContextKeyCol).(*Column)
	

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col)
}

func DeleteCol(w http.ResponseWriter, r *http.Request){
	table := r.Context().Value(ContextKeyTable).(*Table)
	col := r.Context().Value(ContextKeyCol).(*Column)
	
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
	var req RenameColumnRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	col := r.Context().Value(ContextKeyCol).(*Column)
	
	if req.ColName != nil{
		col.Name = *req.ColName
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col)
}