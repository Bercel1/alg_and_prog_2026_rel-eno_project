package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

func (repo *Repository) InsertTask(task *Task, col *Column) (int, error) {
	query := ` INSERT INTO tasks (col_id, name, description, complete, createdAt, updatedAt, deadLine, position)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`
		
	var pk int 
	err := repo.DB.QueryRow(query, col.Id, task.Name, task.Description, false, task.CreatedAt, task.UpdatedAt, task.DeadLine, task.Position).Scan(&pk)
	return pk, err
}

func (repo *Repository) DeleteTask(pk int) error {
	query := ` DELETE FROM tasks WHERE id = $1`
	
	_, err := repo.DB.Exec(query, pk)
	return err
}

func (repo *Repository) PatchTask(task *Task) error {
	query := ` UPDATE tasks SET 
		name = $2,
		description = $3,
		complete = $4,
		updatedAt = $5,
		deadLine = $6,
		importantLevel = $7
	WHERE id = $1`
	
	_, err := repo.DB.Exec(query, task.Id, task.Name, task.Description, task.Complete, task.UpdatedAt, task.DeadLine, task.ImportantLevel)
	return err
}

func (repo *Repository) MoveTaskInCol(col_id, fromPos, toPos int) error {
	if fromPos == toPos {
		return nil
	}
	
	query := `SELECT id FROM tasks WHERE col_id = $1 AND position = $2`
	var taskId int
	err := repo.DB.QueryRow(query, col_id, fromPos).Scan(&taskId)
	if err != nil {
		return err
	}
	
    if fromPos < toPos {
        query = `UPDATE tasks SET position = position - 1 WHERE col_id = $1 AND position > $2 AND position <= $3`
        _, err = repo.DB.Exec(query, col_id, fromPos, toPos)
    } else {
        query = `UPDATE tasks SET position = position + 1 WHERE col_id = $1 AND position >= $2 AND position < $3`
        _, err = repo.DB.Exec(query, col_id, toPos, fromPos)
    }
    if err != nil {
        return err
    }
	
    query = `UPDATE tasks SET position = $2 WHERE id = $1`
    _, err = repo.DB.Exec(query, taskId, toPos)
	return err
}

func (repo *Repository) MoveTaskToCol(pk, colId int) error {
	query := `UPDATE tasks SET col_id = $2 WHERE id = $1`
	
	_, err := repo.DB.Exec(query, pk, colId)
	return err
}