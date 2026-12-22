//#####################
//####  Core v3.1  ####
//#####################

package main

import "net/http"
import "fmt"

// func GetHendler(w http.ResponseWriter, r *http.Request){
	// if r.Method == http.methodGet{
		
	// } else {
		// fmt.Println("onlu GET")
	// }
// }

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("Core v3 is running\n"))
	})

	http.ListenAndServe(":8080", mux)
	
	
}
