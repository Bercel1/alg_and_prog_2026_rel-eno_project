package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "time"

type Task struct {
	Id          	int
	ImportantLevel 	int8
	Position 		int
	Complete    	bool
	Name        	string
	Description 	string
	CreatedAt 		time.Time
	UpdatedAt 		time.Time
	DeadLine		time.Time
	Performers		[]*Client
}

type Table struct {
	Id      	int
	User_id 	int
	Name    	string
	Cols    	[]*Column
	Access 		[]*Client
	CreatedAt	time.Time
}

type Column struct {
	Id    		int
	Name  		string
	Tasks 		[]*Task
	Position 	int
}