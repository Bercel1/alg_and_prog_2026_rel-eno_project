package main

var users = make(map[int]*Client)
var Tables = make(map[int]*Table)

func NewClient(name string) *Client{
	var id int = len(users)
	client := &Client{Name: name, Id: id}
	users[id] = client
	return client
}

// func NewTask(table_id int, name string, description string) *Task{
	// table := Tables[table_id]
	// id := len(table.Cols)
	// task := &Task{Id: id, Name: name, Description: description, Complete: false}
	// table.Tasks = append(table.Cols, task)
	// return task
// }

func NewCollum(name string) *Collum{
	return &Collum{Name: name, Tasks: []*Task{}}
}

func NewTable(user_id int, name string) *Table{
	var id int = len(Tables) 
	table := &Table{Id: id, User_id: user_id, Name: name, Cols: []*Collum{} }
	Tables[id] = table
	return table
}

