package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"
import "encoding/json"

func GetAllTables(w http.ResponseWriter, r *http.Request) {

	res := []*Table{}

	user, err := GetUserID(r)
		
	if err != nil{
		http.Error(w, "X-ID is missing or invalid", 400)
		return
	}

	for _, table := range Tables {
		if table.User_id == user {
			res = append(res, table)
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func DoATable(w http.ResponseWriter, r *http.Request) {
	var req CreateTableRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}
	user, err := GetUserID(r)
		
	if err != nil{
		http.Error(w, "X-ID is missing or invalid", 400)
		return
	}
	table := NewTable(user, req.TableName)
	
	var pk int
	pk, err = db.InsertTable(table)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	table.Id = pk 
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(table)
}

func GetTable(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}

func DeleteTable(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)

	delete(Tables, table.Id)
	w.WriteHeader(http.StatusNoContent)
}

func RenameTable(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)

	var req RenameTableRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	if req.TableName != nil {
		table.Name = *req.TableName
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}
