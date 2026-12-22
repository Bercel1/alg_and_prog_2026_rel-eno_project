package main

import "fmt"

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