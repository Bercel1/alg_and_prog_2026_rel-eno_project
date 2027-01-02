package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "os"
import "context"
import "time"
import "fmt"
import "net/http"
import "go.mongodb.org/mongo-driver/bson/primitive"

type Client struct {
	Id		  primitive.ObjectID `bson:"_id,omitempty"`
	Email     string             `bson:"email"`
	Name      string             `bson:"name"`
	CreatedAt time.Time          `bson:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at"`
}

func (client *Client) String() string {
	return fmt.Sprintf("id %s mail %s name %s", client.Id.Hex(), client.Email, client.Name)
}

var db *AuthStore
func main() {
	var err error
	db, err = NewAuthStore("mongodb://localhost:27017", "AuthDB")
	if err != nil {
		fmt.Printf("error: %v", err)
		return
	}
	defer db.Disconnect(context.Background())

	fmt.Println("The AuthDB was successfully connected")
	fmt.Println("Server starting on :8081")
	
	mux := http.NewServeMux()

	mux.HandleFunc("POST /reg", DoAConn)
	mux.HandleFunc("GET /login", GetConn)
	mux.HandleFunc("GET /jwks.json", GetJWKS)

	// key, err := RSAGenerator()
	// if err != nil {
		// fmt.Printf("fail")
		// os.Exit(1)	
	// }
	
	// err = db.InsertKey(context.Background(), key)
	// if err != nil {
		// fmt.Printf("fail")
		// os.Exit(1)
	// }
	
	// fmt.Printf("good")
	
	err = http.ListenAndServe(":8081", MiddleWareCORS(mux))

	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		os.Exit(1)
	}
}