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
	Name string
	Cols []*Collum
}

type Collum struct{
	Id int
	Name string
	Tasks []*Task
}

type Client struct{
	Name string
	Id int
}