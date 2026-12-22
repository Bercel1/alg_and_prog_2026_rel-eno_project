package main

// REQUEST | from client 

type CreateTableRequest struct{
	UserID int `json:"user_id"`
}

type CreateTaskКequest struct{
	UserID 		int 	`json:"user_id"`
	TableID 	int 	`json:"table_id"`
	Name		string 	`json:"name"`
	Description string	`json:"description"`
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