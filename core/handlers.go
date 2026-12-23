package main

import "net/http"
import "encoding/json"
import "strconv"

func GetAllTables(w http.ResponseWriter, r *http.Request){

	json.NewEncoder(w).Encode(Tables)
}

func DoATable(w http.ResponseWriter, r *http.Request){
	var req CreateTableRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
	}
	
	table := NewTable(req.MasterID, req.TableName)
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(table)
}