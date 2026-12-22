//#####################
//####  Core v2.1  ####
//#####################

package main

import "fmt"

type Client struct{
	Name string
	Id int
}

var users = make(map[int]*Client)

func NewClient(name string) *Client{
	var id int = len(users)
	client := &Client{Name: name, Id: id}
	users[id] = client
	return client
}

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

var Tables = make(map[int]*Table)

func NewTask(table_id int, name string, description string) *Task{
	table := Tables[table_id]
	id := len(table.Tasks)
	task := &Task{Id: id, Name: name, Description: description, Complete: false}
	table.Tasks = append(table.Tasks, task)
	return task
}

func NewTable(user_id int) *Table{
	var id int = len(Tables) 
	table := &Table{Id: id, User_id: user_id}
	Tables[id] = table
	return table
}

func main(){
	var me *Client = NewClient("me")
	for i:= 0; i < 2; i++{
		NewTable(0)
	}
	MyTables(me)
	NewClient("Oleg")
	NewClient("She")
	NewTask(0, "Task1", "idk")
	NewTask(0, "Task2", "Its task 2")
	NewTask(0, "Task3", "Hi")
	CheckTasks(0)
	DoneTask(0, 0)
	ChangeTaskName(0, 0, "first")
	ChangeTaskDescription(0, 1, "Second")
	CheckTasks(0)
}

func MyTables(client *Client){
	for i := 0; i < len(Tables); i++ {
		if Tables[i].User_id == client.Id{
			fmt.Print(i, " ")
		}
	}
}

func CheckTasks(table_id int){
	table := Tables[table_id]
	for i := 0; i < len(table.Tasks); i++{
		task := table.Tasks[i]
		fmt.Println(task.Name, " ", task.Description, task.Complete)
	}
}

func DoneTask(table_id int, task_id int){
	task := Tables[table_id].Tasks[task_id]
	if task.Complete{
		task.Complete = false
	} else {
		task.Complete = true
	}
}

func ChangeTaskName(table_id int, task_id int, new_name string){
	Tables[table_id].Tasks[task_id].Name = new_name
}

func ChangeTaskDescription(table_id int, task_id int, new_description string){
	Tables[table_id].Tasks[task_id].Description = new_description
}