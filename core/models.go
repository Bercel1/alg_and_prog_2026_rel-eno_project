package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

type Task struct {
	Id          int
	Name        string
	Description string
	Complete    bool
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

type Client struct {
	Name string
	Id   int
}
