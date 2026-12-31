package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "database/sql"
import _ "modernc.org/sqlite"

func (repo *Repository) InsertTable(table *Table) (int, error) {
	query := ` INSERT INTO tables (name, user_id, createdAt)
		VALUES ($1, $2, $3) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, table.Name, table.User_id, table.CreatedAt).Scan(&pk)
	return pk, err
}

func (repo *Repository) SelectTableByUser(user int) ([]*Table, error) {
	query := ` SELECT id, name, createdAt FROM tables WHERE user_id = $1 `
	
	tableRows, err := repo.DB.Query(query, user)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	defer tableRows.Close()
	
	tables := []*Table{}
	for tableRows.Next() {
		var table Table
		
		err := tableRows.Scan(&table.Id, &table.Name, &table.CreatedAt)
		if err != nil {
			return nil, err
		}
		
		query = ` SELECT id, name, position FROM columns WHERE table_id = $1 ORDER BY position`
		
		colRows, err := repo.DB.Query(query, table.Id)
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
			err := colRows.Scan(&col.Id, &col.Name, &col.Position)
			if err != nil {
				return nil, err
			}
			
			query := ` SELECT id, name, description, complete, createdAt, updatedAt, deadLine, importantLevel, position FROM tasks WHERE col_id = $1 ORDER BY position`
			
			taskRows, err := repo.DB.Query(query, col.Id)
			if err != nil {
				if err == sql.ErrNoRows {
					return nil, nil
				}
				return nil, err
			}
			defer taskRows.Close()
			
			tasks := []*Task{}
			for taskRows.Next() {
				var task Task
				err := taskRows.Scan(&task.Id, &task.Name, &task.Description, &task.Complete, &task.CreatedAt, &task.UpdatedAt, &task.DeadLine, &task.ImportantLevel, &task.Position)
				if err != nil {
					return nil, err
				}
				
				tasks = append(tasks, &task) 
			}
			
			col.Tasks = tasks
			cols = append(cols, &col)
		}
		
		table.Cols = cols
		tables = append(tables, &table)
	}

	return tables, nil
}

func (repo *Repository) SelectTable(pk int) (*Table, error) {
	query := ` SELECT id, name, user_id, createdAt FROM tables WHERE id = $1 `
	
	var table Table
	
	err := repo.DB.QueryRow(query, pk).Scan(&table.Id, &table.Name, &table.User_id, &table.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	
	query = ` SELECT id, name, position FROM columns WHERE table_id = $1 ORDER BY position`
	
	colRows, err := repo.DB.Query(query, pk)
	if err != nil {
		return nil, err
	}
	defer colRows.Close()
	
	cols := []*Column{}
	for colRows.Next() {
		var col Column
		err := colRows.Scan(&col.Id, &col.Name, &col.Position)
		if err != nil {
			return nil, err
		}
		
		query := ` SELECT id, name, description, complete, createdAt, updatedAt, deadLine, importantLevel, position FROM tasks WHERE col_id = $1 ORDER BY position`
		
		taskRows, err := repo.DB.Query(query, col.Id)
		if err != nil {
			return nil, err
		}
		defer taskRows.Close()
		
		tasks := []*Task{}
		for taskRows.Next() {
			var task Task
			err := taskRows.Scan(&task.Id, &task.Name, &task.Description, &task.Complete, &task.CreatedAt, &task.UpdatedAt, &task.DeadLine, &task.ImportantLevel, &task.Position)
			if err != nil {
				return nil, err
			}
			
			tasks = append(tasks, &task) 
		}
		
		col.Tasks = tasks
		cols = append(cols, &col)
	}
	
	table.Cols = cols
	return &table, nil
}

func (repo *Repository) DeleteTable(pk int) error {
	query := ` DELETE FROM tables WHERE id = $1`
	_, err := repo.DB.Exec(query, pk)
	return err
}

func (repo *Repository) PatchTable(pk int, name string) error {
	query := ` UPDATE tables SET name = $1 WHERE id = $2`
	_, err := repo.DB.Exec(query, name, pk)
	return err
}