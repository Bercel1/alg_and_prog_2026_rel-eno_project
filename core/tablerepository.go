package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "database/sql"
import _ "modernc.org/sqlite"

func (repo *Repository) InsertTable(user_id int, name string) (*Table, error) {
	query := ` INSERT INTO tables (name, user_id)
		VALUES ($1, $2) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, name, user_id).Scan(&pk)
	if err != nil {
		return nil, err
	}
	
	return &Table{Id: pk, User_id: user_id, Name: name}, nil
}

func (repo *Repository) SelectTable(pk int) (*Table, error) {
	query := ` SELECT id, name, user_id FROM tables WHERE id = $1 `
	
		var table Table
	
	err := repo.DB.QueryRow(query, pk).Scan(&table.Id, &table.Name, &table.User_id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	
	return &table, nil
}

func (repo *Repository) DeleteTable(pk int) error {
	query := ` DELETE FROM tables WHERE id = $1`
	_, err := repo.DB.Exec(query, pk)
	return err
}

func (repo *Repository) RenameTable(pk int, name string) error {
	query := ` UPDATE tables SET name = $1 WHERE id = $2`
	_, err := repo.DB.Exec(query, name, pk)
	return err
}