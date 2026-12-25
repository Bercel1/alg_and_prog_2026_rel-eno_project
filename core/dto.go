package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

// REQUEST | from client 

type CreateTableRequest struct{
	TableName 	Column 	`json:"name"`
}

type RenameTableRequest struct{
	TableName *Column `json:"name"`
}

type CreateCollumRequest struct{
	ColName Column `json:"name"`
}

type RenameCollumRequest struct{
	ColName *Column `json:"name"`
}

type CreateTaskRequest struct{
	TaskName			Column 	`json:"name"`
	TaskDescription 	*Column	`json:"description"`
}

type RedactTaskRequest struct{
	UserID 		*int 	`json:"user_id"`
	TableID 	*int 	`json:"table_id"`
	Name		*Column 	`json:"name"`
	Description *Column	`json:"description"`
}

// RESPONSE | from server

type TaskResponse struct{
	ID 			int 	`json:"id"`
	TableID 	int 	`json:"table_id"`
	Name		Column 	`json:"name"`
	Description Column	`json:"description"`
	Complete	bool	`json:"complete"`
}

type ErrorResponse struct{
	Error Column `json:"error"`
}