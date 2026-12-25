package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"
import "encoding/json"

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

func DeleteTask(w http.ResponseWriter, r *http.Request){
	task := r.Context().Value(ContextKeyTask).(*Task)
	col := r.Context().Value(ContextKeyCol).(*Column)
	
	var taskId int
	
	for i, _ := range col.Tasks{
		if col.Tasks[i].Id == task.Id{
			taskId = i
			break
		}
	}
	
	col.Tasks = append(col.Tasks[:taskId], col.Tasks[taskId+1:]...)
	w.WriteHeader(http.StatusOK)
}

func PatchTask(w http.ResponseWriter, r *http.Request){
	var req PatchTaskRequest
	task := r.Context().Value(ContextKeyTask).(*Task)
	
	err := json.NewDecoder(r.Body).Decode(&req)
	
	if err != nil{
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	if req.Name != nil{
		task.Name = *req.Name
	}
	if req.Description != nil{
		task.Description = *req.Description
	}
	if req.Complete != nil{
		task.Complete = *req.Complete
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}