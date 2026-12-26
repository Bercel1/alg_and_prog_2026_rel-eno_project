package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

//######################
//####  Core v3.15  ####
//######################

import "net/http"
import "fmt"
import "os"

func main() {
	mux := http.NewServeMux()
	
	StartRoutes(mux)

	fmt.Println("Server starting on :8080")
	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		os.Exit(1)
	}

}
