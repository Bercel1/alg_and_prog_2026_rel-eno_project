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