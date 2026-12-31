package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"
import "encoding/json"
import "fmt"

func GetAllCols(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table.Cols)
}

func DoACol(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)

	var req CreateColumnRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	col := NewColumn(req.ColName, len(table.Cols))
	table.Cols = append(table.Cols, col)

	var pk int
	pk, err = db.InsertCol(col, table)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	col.Id = pk

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(col)
}

func GetACol(w http.ResponseWriter, r *http.Request) {
	col := r.Context().Value(ContextKeyCol).(*Column)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col)
}

func DeleteCol(w http.ResponseWriter, r *http.Request) {
	col := r.Context().Value(ContextKeyCol).(*Column)

	err := db.DeleteCol(col.Id)
	if err != nil {
		http.Error(w, "db delete error", 500)
		return
	}
	w.WriteHeader(204)
}

func PatchCol(w http.ResponseWriter, r *http.Request) {
	var req PatchColumnRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	col := r.Context().Value(ContextKeyCol).(*Column)

	if req.ColName != nil {
		col.Name = *req.ColName
		err := db.PatchCol(col)
		if err != nil {
			http.Error(w, "db error", 500)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col)
}

func MoveCol(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)
	col := r.Context().Value(ContextKeyCol).(*Column)
	
	var req MoveColumnRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	err = db.MoveCol(table.Id, col.Position, *req.Position)
	if err != nil {
		fmt.Printf("error: %v", err)
		http.Error(w, "db error", 500)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}