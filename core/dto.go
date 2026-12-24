package main

// REQUEST | from client 

type CreateTableRequest struct{
	TableName 	string 	`json:"name"`
}

type RenameTableRequest struct{
	TableName *string `json:"name"`
}

type CreateCollumRequest struct{
	ColName string `json:"name"`
}

type RenameCollumRequest struct{
	ColName *string `json:"name"`
}

type CreateTaskRequest struct{
	UserID 		int 	`json:"user_id"`
	TableID 	int 	`json:"table_id"`
	Name		string 	`json:"name"`
	Description string	`json:"description"`
}

type RedactTaskRequest struct{
	UserID 		*int 	`json:"user_id"`
	TableID 	*int 	`json:"table_id"`
	Name		*string 	`json:"name"`
	Description *string	`json:"description"`
}

// RESPONSE | from server

type TaskResponse struct{
	ID 			int 	`json:"id"`
	TableID 	int 	`json:"table_id"`
	Name		string 	`json:"name"`
	Description string	`json:"description"`
	Complete	bool	`json:"complete"`
}

type ErrorResponse struct{
	Error string `json:"error"`
}