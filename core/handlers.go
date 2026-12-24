package main

import "net/http"
import "encoding/json"
import "strconv"
import "context"

type ContextKey string
const ContextKeyTable ContextKey = "table"
const ContextKeyCol ContextKey = "col"

func GetUserID(r *http.Request) int{
	idStr := r.Header.Get("X-ID")
    id, _ := strconv.Atoi(idStr)
    return id
}

func MiddleWareCheckTableOwner(next http.HandlerFunc) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
        tableID, err := strconv.Atoi(r.PathValue("table_id"))
		table := Tables[tableID]
		
		if err != nil {
			http.Error(w, "Bad ID", 400)
			return
		}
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

// func DoATask(w http.ResponseWriter, r *http.Request){
    // tableIDStr := r.PathValue("table_id")
    
    // tableID, err := strconv.Atoi(tableIDStr)
    // if err != nil {
        // http.Error(w, "Invalid table ID", 400)
        // return
    // }
	
	// table := Tables[tableID]
	
	// if table == nil{
		// http.Error(w, "Table not found", 404)
		// return
	// }
// }