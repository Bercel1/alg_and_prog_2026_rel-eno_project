package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import _ "modernc.org/sqlite"

func (repo *Repository) InsertCol(col *Column, table *Table) (int, error) {
	query := ` INSERT INTO columns (table_id, name)
		VALUES ($1, $2) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, table.Id, col.Name).Scan(&pk)
	return pk, err
}