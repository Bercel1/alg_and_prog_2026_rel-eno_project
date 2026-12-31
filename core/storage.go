package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "time"

func NewTask(name string, description string, pos int) *Task {
	task := &Task{Name: name, Description: description, Complete: false, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), Position: pos}
	return task
}

func NewColumn(name string, pos int) *Column {
	col := &Column{Name: name, Tasks: []*Task{}, Position: pos}
	return col
}

func NewTable(user_id int, name string) *Table {
	table := &Table{User_id: user_id, Name: name, Cols: []*Column{}, CreatedAt: time.Now().UTC()}
	return table
}
