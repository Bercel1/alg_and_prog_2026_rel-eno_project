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

type Table struct{
	Id int
	User_id int
}

var Tables = make(map[int]*Table)

func NewTable(user_id int) *Table{
	var id int = len(Tables) 
	table := &Table{Id: id, User_id: user_id}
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
}

func MyTables(client *Client){
	for i := 0; i < len(Tables); i++ {
		if Tables[i].User_id == client.Id{
			fmt.Print(i, " ")
		}
	}
}
