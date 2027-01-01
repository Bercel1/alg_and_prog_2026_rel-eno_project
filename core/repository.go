package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "fmt"
import "database/sql"
import _ "modernc.org/sqlite"
import "os"

func init() {
	os.MkdirAll("./data", 0755)
}

type Repository struct{
	DB *sql.DB
}

func NewRepository(dbPath string) (*Repository, error){
	db, err := sql.Open("sqlite", dbPath)
	
	if err != nil{
		return nil, fmt.Errorf("failed DB launch %w", err)
	}
	
	err = db.Ping()
	if err != nil{
		return nil, fmt.Errorf("failed DB ping %w", err)
	}
	
	repo := Repository{DB: db}
	
	err = repo.RepositoryInit()
	if err != nil{
		return nil, fmt.Errorf("failed DB init %w", err)
	}
	return &repo, nil
}

func (repo *Repository) RepositoryClose() error{
	return repo.DB.Close()
}

func (repo *Repository) RepositoryInit() error{
	query := `
	CREATE TABLE IF NOT EXISTS tables (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		createdAt TIMESTAMP NOT NULL
	);

	CREATE TABLE IF NOT EXISTS columns (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		table_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		position INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (table_id) REFERENCES tables(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		col_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		complete BOOLEAN NOT NULL DEFAULT 0,
		createdAt TIMESTAMP NOT NULL,
		UpdatedAt TIMESTAMP NOT NULL,
		deadLine TIMESTAMP,
		importantLevel INTEGER NOT NULL DEFAULT 0,
		position INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (col_id) REFERENCES columns(id) ON DELETE CASCADE
	);
	
	CREATE TABLE IF NOT EXISTS clients (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL DEFAULT '',
		name TEXT NOT NULL DEFAULT '',
		createdAt TIMESTAMP NOT NULL
	);
	`
	_, err := repo.DB.Exec(query)
	return err
}