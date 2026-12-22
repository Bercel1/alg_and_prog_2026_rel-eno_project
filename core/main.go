//#####################
//####  Core v3.1  ####
//#####################

package main

import "net/http"
import "encoding/json"
import "strconv"

func GetAllTables(w http.ResponseWriter, r *http.Request){
	json.NewEncoder(w).Encode(Tables)
}

func GetAllTasks(w http.ResponseWriter, r *http.Request){
	projectIdstr := r.PathValue("project_id")
	
	projectId, _ := strconv.Atoi(projectIdstr)
	
	project := Tables[projectId]
	if project == nil {
		http.Error(w, "Project not found", 404)
		return
	} 
	json.NewEncoder(w).Encode(project.Tasks)
}

func DoATable(w http.ResponseWriter, r *http.Request){
	var req CreateProjectRequest
	
	err := json.Newdecoder(r.body).Decode(&req)
	
	if err := nil{
		http.Error(w, "Invalid JSON", 400)
	}
	
	table := NewTable(req.UserID)
	
	w.WriteHeader(http,StatusCreated)
	json.NewEncoder(w).Encode(table)
}

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tables", GetAllTables)
	mux.HandleFunc("GET /tables/{project_id}", GetAllTasks)
	mux.HandleFunc("POST /tables", DoATable)

	http.ListenAndServe(":8080", mux)
	
	
}
