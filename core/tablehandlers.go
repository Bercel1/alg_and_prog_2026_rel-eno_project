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

	rows, err := db.DB.Query("SELECT name, id FROM tables WHERE user_id = $1", user)
	if err != nil {
		http.Error(w, "db query error", 500)
		return
	}
	
	defer rows.Close()
	
	var name string
	var id int
	
	for rows.Next() {
		err := rows.Scan(&name, &id)
		if err != nil {
			http.Error(w, "db error", 500)
			return
		}
		
		table := Table{Id: id, Name: name}
		
		colRows, err := db.DB.Query("SELECT name, id FROM columns WHERE table_id = $1", id)
		if err != nil {
			http.Error(w, "db error", 500)
			return
		}
		
		cols := []*Column{}
		
		var colName string
		var colId int
		for colRows.Next() {
			err := colRows.Scan(&colName, &colId)
			if err != nil {
				http.Error(w, "db error", 500)
				return
			}
			col := Column{Id: colId, Name: colName}
			
			taskRows, err := db.DB.Query("SELECT id, name, description, complete FROM tasks WHERE col_id = $1", colId)
			if err != nil {
				http.Error(w, "db error", 500)
				return
			}
			
			tasks := []*Task{}
			
			var taskId int
			var taskName string 
			var taskDescription string
			var taskComplete bool 
			for  taskRows.Next() {
				err := taskRows.Scan(&taskId, &taskName, &taskDescription, &taskComplete)
				if err != nil {
					http.Error(w, "db error", 500)
					return
				}
				
				task := Task{Id: taskId, Name: taskName, Description: taskDescription, Complete: taskComplete}
				tasks = append(tasks, &task)
			}
			taskRows.Close()
			
			col.Tasks = tasks
			cols = append(cols, &col)
		}
		colRows.Close()
		
		table.Cols = cols
		
		res = append(res, &table)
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
	
	table, err := db.InsertTable(user, req.TableName)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(table)
}

func GetTable(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)
	id := table.Id

	table, err := db.SelectTable(id)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	
	if table == nil {
		http.Error(w, "table not found", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}

func DeleteTable(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)
	id := table.Id
	
	err := db.DeleteTable(id)
	if err != nil {
		http.Error(w, "bd error", 500)
		return
	}
	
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

	id := table.Id

	if req.TableName != nil {
		err := db.RenameTable(id, *req.TableName)
		if err != nil {
			http.Error(w, "bd error", 500)
			return
		}
		table.Name = *req.TableName
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}
