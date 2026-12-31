package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

//######################
//####  Core v4.13  ####
//######################

import "net/http"
import "fmt"
import "os"

var db *Repository

func main() {
	var err error
	db, err = NewRepository("./data/db.sqlite3")
	
	if err != nil{
		fmt.Printf("Failed to connect db: %v\n", err)
		os.Exit(1)
	}
	defer db.RepositoryClose()
	
	fmt.Println("The DB was successfully connected")
	fmt.Println("Server starting on :8080")
	
	mux := http.NewServeMux()

	StartRoutes(mux)

	err = http.ListenAndServe(":8080", MiddleWareCORS(mux))

	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		os.Exit(1)
	}
}
