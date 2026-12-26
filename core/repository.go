package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "fmt"
import "database/sql"
//import "modernc.org/sqlite"

type Repository struct{
	DB *sql.DB
}

func NewRepository(dbPath string) (*Repository, error){
	db, err := sql.Open("sqlite", dbPath)
	
	if err != nil{
		return nil, fmt.Errorf("failed DB launch %v", err)
	}
	
	repo := Repository{DB: db}
	return &repo, nil
}

func (repo *Repository) RepositoryClose() error{
	return repo.DB.Close()
}