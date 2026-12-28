package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

// import "database/sql"
// import _ "modernc.org/sqlite"

func (repo *Repository) InsertTask(task *Task, col *Column) (int, error) {
	query := ` INSERT INTO tasks (col_id, name, description, complete)
		VALUES ($1, $2, $3, $4) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, col.Id, task.Name, task.Description, false).Scan(&pk)
	return pk, err
}

func (repo *Repository) DeleteTask(pk int) error {
	query := ` DELETE FROM tasks WHERE id = $1`
	
	_, err := repo.DB.Exec(query, pk)
	return err
}

func (repo *Repository) PatchTask(task *Task) error {
	query := ` UPDATE tasks SET name = $2, description = $3, complete = $4 WHERE id = $1`
	
	_, err := repo.DB.Exec(query, task.Id, task.Name, task.Description, task.Complete)
	return err
}