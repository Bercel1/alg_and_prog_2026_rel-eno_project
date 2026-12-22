//#####################
//####  Core v2.3  ####
//#####################

package main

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
