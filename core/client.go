package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "time"
import "database/sql"
import _ "modernc.org/sqlite"

func (repo *Repository) SelectOrInsertClient(email string) (*Client, error) {
	query := ` SELECT id, name, email, createdAt FROM clients WHERE email = $1`
	
	var client Client
	
	err := repo.DB.QueryRow(query, email).Scan(&client.Id, &client.Name, &client.Email, &client.CreatedAt)
	if err == nil {
		return &client, nil
	} else if err != sql.ErrNoRows {
		return nil, err
	} 
	
	client.Email = email
	client.CreatedAt = time.Now().UTC()
	
	query = ` INSERT INTO clients (email, createdAt) VALUES($1, $2) RETURNING id`
	
	err = repo.DB.QueryRow(query, email, client.CreatedAt).Scan(&client.Id)
	
	return &client, err
}

type Client struct {
	Id 						int
	Name 					string
	Email					string
	CreatedAt				time.Time
}