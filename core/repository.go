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
		name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS columns (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		table_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		FOREIGN KEY (table_id) REFERENCES tables(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		col_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		complete BOOLEAN NOT NULL DEFAULT 0,
		FOREIGN KEY (col_id) REFERENCES columns(id) ON DELETE CASCADE
	);
	`
	_, err := repo.DB.Exec(query)
	return err
}

func (repo *Repository) InsertTable(table *Table) (int, error) {
	query := ` INSERT INTO tables (name, user_id)
		VALUES ($1, $2) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, table.Name, table.User_id).Scan(&pk)
	return pk, err
}

func (repo *Repository) InsertCol(col *Column, table *Table) (int, error) {
	query := ` INSERT INTO columns (table_id, name)
		VALUES ($1, $2) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, table.Id, col.Name).Scan(&pk)
	return pk, err
}

func (repo *Repository) InsertTask(task *Task, col *Column) (int, error) {
	query := ` INSERT INTO tasks (col_id, name, description)
		VALUES ($1, $2, $3) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, col.Id, task.Name, task.Description).Scan(&pk)
	return pk, err
}