package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "fmt"
import "time"
import "net/http"
import "encoding/json"

func GetAllTasks(w http.ResponseWriter, r *http.Request) {
	col := r.Context().Value(ContextKeyCol).(*Column)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(col.Tasks)
}

func GetATask(w http.ResponseWriter, r *http.Request) {
	task := r.Context().Value(ContextKeyTask).(*Task)
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func DoATask(w http.ResponseWriter, r *http.Request) {
	col := r.Context().Value(ContextKeyCol).(*Column)
	
	var req CreateTaskRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	desc := ""
	if req.TaskDescription != nil {
		desc = *req.TaskDescription
	}

	task := NewTask(req.TaskName, desc, len(col.Tasks))

	var pk int
	pk, err = db.InsertTask(task, col)
	if err != nil {
		http.Error(w, "db error", 500)
		fmt.Printf("   error: %v", err)
		return
	}
	task.Id = pk

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func DeleteTask(w http.ResponseWriter, r *http.Request) {
	task := r.Context().Value(ContextKeyTask).(*Task)

	err := db.DeleteTask(task.Id)
	if err != nil {
		fmt.Printf("   error: %v", err)
		http.Error(w, "db error", 500)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

func PatchTask(w http.ResponseWriter, r *http.Request) {
	task := r.Context().Value(ContextKeyTask).(*Task)

	var req PatchTaskRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	if req.Name != nil {
		task.Name = *req.Name
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Complete != nil {
		task.Complete = *req.Complete
	}
	if req.ImportantLevel != nil {
		task.ImportantLevel = *req.ImportantLevel
	}
	if req.ClearDeadLine != nil && *req.ClearDeadLine {
		task.DeadLine = time.Time{}
	} else if req.DeadLine != nil {
		task.DeadLine = *req.DeadLine
	}
	
	task.UpdatedAt = time.Now().UTC()
	
	err = db.PatchTask(task)
	if err != nil {
		fmt.Printf("error: %v", err)
		http.Error(w, "db error", 500)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func MoveTask(w http.ResponseWriter, r *http.Request) {
	table := r.Context().Value(ContextKeyTable).(*Table)
	task := r.Context().Value(ContextKeyTask).(*Task)
	
	var req MoveTaskRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	if req.Col != nil {
		err := db.MoveTaskToCol(task.Id, *req.Col)
		if err != nil {
			fmt.Printf("error: %v", err)
			http.Error(w, "db error", 500)
			return
		}
	}
	if req.Position != nil {
		err := db.MoveTaskInCol(*req.Col, task.Position, *req.Position)
		if err != nil {
			fmt.Printf("error: %v", err)
			http.Error(w, "db error", 500)
			return
		}
	}
	
	
	table, err = db.SelectTable(table.Id)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(table)
}