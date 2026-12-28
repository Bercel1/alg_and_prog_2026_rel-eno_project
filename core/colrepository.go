package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "database/sql"
import _ "modernc.org/sqlite"

func (repo *Repository) InsertCol(col *Column, table *Table) (int, error) {
	query := ` INSERT INTO columns (table_id, name)
		VALUES ($1, $2) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, table.Id, col.Name).Scan(&pk)
	return pk, err
}

func (repo *Repository) SelectCol(pk int) (*Column, error) {
	query := ` SELECT id, name FROM columns WHERE table_id = $1`
	
	var col Column
	
	err := repo.DB.QueryRow(query, pk).Scan(&col.Id, &col.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	
	return &col, nil
}	

func (repo *Repository) DeleteCol(pk int) error {
	query := ` DELETE FROM columns WHERE id = $1`
	
	_, err := repo.DB.Exec(query, pk)
	return err
}

func (repo *Repository) RenameCol(pk int, name string) error {
	query := ` UPDATE columns SET name = $1 WHERE id = $2`
	_, err := repo.DB.Exec(query, name, pk)
	return err
}

func (repo *Repository) SelectAllCols(pk int) ([]*Column, error) {
	query := ` SELECT id, name FROM columns WHERE table_id = $1`
	colRows, err := repo.DB.Query(query, pk)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	
	defer colRows.Close()
	
	cols := []*Column{}
	for colRows.Next() {
		var col Column
		err := colRows.Scan(&col.Id, &col.Name)
		if err != nil {
			return nil, err
		}
		
		query := ` SELECT id, name, description, complete FROM tasks WHERE col_id = $1`
		taskRows, err := repo.DB.Query(query, col.Id)
		if err != nil {
			if err == sql.ErrNoRows {
				break
			}
			return nil, err
		}
		
		tasks := []*Task{}
		for taskRows.Next() {
			var task Task
			err := taskRows.Scan(&task.Id, &task.Name, &task.Description, &task.Complete)
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, &task)
		}
		taskRows.Close()
		col.Tasks = tasks
		cols = append(cols, &col)
	}
	
	return cols, nil
}