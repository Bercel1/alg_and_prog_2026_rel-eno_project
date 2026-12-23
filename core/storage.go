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

func NewCollum() Collum{
	return Collum{Id: 0, Name: "1"}
}

func NewTable(user_id int, name string) *Table{
	var id int = len(Tables) 
	table := &Table{Id: id, User_id: user_id, Name: name}
	Tables[id] = table
	return table
}

