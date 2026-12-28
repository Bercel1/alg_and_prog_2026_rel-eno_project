package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

// import "time"

// type Client struct {
	// Id 			int
	// Name 		string
	// Password 	string
// }

type Task struct {
	Id          	int
	Name        	string
	Description 	string
	Complete    	bool
	// TimeCreate 		time.Time
	// TimeUpdate 		time.Time
	// ImportantLevel 	int
	// Performers		[]*Client		
}

type Table struct {
	Id      int
	User_id int
	Name    string
	Cols    []*Column
}

type Column struct {
	Id    int
	Name  string
	Tasks []*Task
}