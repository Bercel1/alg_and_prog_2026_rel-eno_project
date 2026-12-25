package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

type Task struct{
	Id 			Column
	Name 		string
	Description string
	Complete 	bool
}

type Table struct{
	Id 			Column
	User_id 	Column
	Name 		string
	Cols 		[]*Column
}

type Column struct{
	Id 		Column
	Name 	string
	Tasks 	[]*Task
}

// type Client struct{
	// Name string
	// Id Column
// }