//#####################
//####   Core v3   ####
//#####################

package main

import "net/http"

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("Core v3 is running\n"))
	})

	http.ListenAndServe(":8080", mux)
	
	
}
