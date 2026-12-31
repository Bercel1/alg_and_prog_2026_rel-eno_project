package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

func (repo *Repository) InsertCol(col *Column, table *Table) (int, error) {
	query := ` INSERT INTO columns (table_id, name, position)
		VALUES ($1, $2, $3) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, table.Id, col.Name, col.Position).Scan(&pk)
	return pk, err
}

func (repo *Repository) DeleteCol(pk int) error {
	query := ` DELETE FROM columns WHERE id = $1`
	
	_, err := repo.DB.Exec(query, pk)
	return err
}

func (repo *Repository) PatchCol(col *Column) error {
	query := ` UPDATE columns SET name = $2 WHERE id = $1`
	
	_, err := repo.DB.Exec(query, col.Id, col.Name)
	return err
}

func (repo *Repository) MoveCol(table_id int, fromPos, toPos int) error {
    if fromPos == toPos {
        return nil
    }

    query := `SELECT id FROM columns WHERE table_id = $1 AND position = $2`
    var colId int
    err := repo.DB.QueryRow(query, table_id, fromPos).Scan(&colId)
    if err != nil {
        return err
    }

    if fromPos < toPos {
        query = `UPDATE columns SET position = position - 1 WHERE table_id = $1 AND position > $2 AND position <= $3`
        _, err = repo.DB.Exec(query, table_id, fromPos, toPos)
    } else {
        query = `UPDATE columns SET position = position + 1 WHERE table_id = $1 AND position >= $2 AND position < $3`
        _, err = repo.DB.Exec(query, table_id, toPos, fromPos)
    }
    if err != nil {
        return err
    }

    query = `UPDATE columns SET position = $2 WHERE id = $1`
    _, err = repo.DB.Exec(query, colId, toPos)
    return err
}