package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"
import "encoding/json"
import "strconv"

func GetAllTasks(w http.ResponseWriter, r *http.Request){
	col := r.Context().Value(ContextKeyCol).(*Column)
	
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
	
	col := r.Context().Value(ContextKeyCol).(*Column)
	
	if req.TaskDescription == nil{
		*req.TaskDescription = ""
	}
	
	task := NewTask(req.TaskName, *req.TaskDescription)
	
	col.Tasks = append(col.Tasks, task)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func GetATask(w http.ResponseWriter, r *http.Request){
	task := r.Context().Value(ContextKeyTask).(*Task)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}