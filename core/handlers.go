package main

import "net/http"
import "encoding/json"
import "strconv"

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
    tableIDStr := r.PathValue("table_id")
    
    tableID, err := strconv.Atoi(tableIDStr)
    if err != nil {
        http.Error(w, "Invalid table ID", 400)
        return
    }
	
	table := Tables[tableID]
	
	if table == nil{
		http.Error(w, "Table not found", 404)
		return
	}
	
	if table.User_id != GetUserID(r){
		http.Error(w, "Unavailable Table", 423) 
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}