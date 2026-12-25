package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

var Tables = make(map[int]*Table)

var nextTableId int
var nextColId 	int
var nextTaskId	int

func NewTask(name string, description string) *Task{
	task := &Task{Id: nextTaskId, Name: name, Description: description, Complete: false}
	nextTaskId ++
	return task
}

func NewColumn(name string) *Column{
	col := &Column{Id: nextColId, Name: name, Tasks: []*Task{} }
	nextColId ++
	return col
}

func NewTable(user_id int, name string) *Table{
	table := &Table{Id: nextTableId, User_id: user_id, Name: name, Cols: []*Column{} }
	Tables[nextTableId] = table
	nextTableId ++
	return table
}

