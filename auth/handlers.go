package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "time"
import "fmt"
import "context"
import "net/http"
import "encoding/json"

func DoAConn(w http.ResponseWriter, r *http.Request) {
	var req CreateConnRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		fmt.Printf("error: %v", err)
		http.Error(w, "Invalid JSON", 400)
		return
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	alreadyReg, err := db.InsertConn(ctx, req.Email, req.Name)
	if err != nil {
		fmt.Printf("error: %v", err)
		http.Error(w, "db error", 500)
		return
	}
	
	if alreadyReg {
		http.Error(w, "already reg", 409)
		return
	}
	
	client, err := db.SelectConn(ctx, req.Email)
	if err != nil {
		fmt.Printf("error: %v", err)
		http.Error(w, "db error", 500)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(client)
}

func GetConn(w http.ResponseWriter, r *http.Request) {
    email := r.URL.Query().Get("email")
    if email == "" {
        http.Error(w, "email required", 400)
        return
    }
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	client, err := db.SelectConn(ctx, email)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(client)
}
