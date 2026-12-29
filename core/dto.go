package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

// REQUEST | from client

type CreateTableRequest struct {
	TableName string `json:"name"`
}

type RenameTableRequest struct {
	TableName *string `json:"name"`
}

type CreateColumnRequest struct {
	ColName string `json:"name"`
}

type RenameColumnRequest struct {
	ColName *string `json:"name"`
}

type CreateTaskRequest struct {
	TaskName        string  `json:"name"`
	TaskDescription *string `json:"description"`
}

type PatchTaskRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Complete    *bool   `json:"complete"`
}

type MoveTaskRequest struct {
	NewColumnPos	*int `json:"col_pos"`
	NewTaskPos		*int `json:"task_pos"`
}

type MoveColumnRequest struct {
	NewColumnPos *int `json:"col_pos"`
}

//RESPONCE | from server

type StatusCheckResponse struct {
	IsWork bool `json:"is_work"`
}
