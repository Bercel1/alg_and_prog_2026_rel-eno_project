package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

// import "database/sql"
// import _ "modernc.org/sqlite"

func (repo *Repository) InsertTask(task *Task, col *Column) (int, error) {
	query := ` INSERT INTO tasks (col_id, name, description)
		VALUES ($1, $2, $3) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, col.Id, task.Name, task.Description).Scan(&pk)
	return pk, err
}

// func (repo *Repository) 