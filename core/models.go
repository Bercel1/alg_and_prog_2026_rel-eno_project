package main

type Task struct{
	Id int
	Name string
	Description string
	Complete bool
}

type Table struct{
	Id int
	User_id int
	Tasks []*Task
}

type Client struct{
	Name string
	Id int
}