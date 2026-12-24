package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

var users = make(map[int]*Client)
var Tables = make(map[int]*Table)

func NewClient(name string) *Client{
	var id int = len(users)
	client := &Client{Name: name, Id: id}
	users[id] = client
	return client
}

func NewTask(name string, description string) *Task{
	task := &Task{Name: name, Description: description, Complete: false}
	return task
}

func NewCollum(name string) *Collum{
	return &Collum{Name: name, Tasks: []*Task{}}
}

func NewTable(user_id int, name string) *Table{
	var id int = len(Tables) 
	table := &Table{Id: id, User_id: user_id, Name: name, Cols: []*Collum{} }
	Tables[id] = table
	return table
}

