package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "net/http"
import "encoding/json"

func GetStatus(w http.ResponseWriter, r *http.Request){
	resp := StatusCheckResponse { IsWork: true, }
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}