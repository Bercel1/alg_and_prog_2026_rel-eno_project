package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import _ "modernc.org/sqlite"
import "net/http"
import "strconv"
import "context"
import "time"
import "fmt"
import "os"

type ContextKey string

const ContextKeyTable ContextKey = "table"
const ContextKeyCol ContextKey = "col"
const ContextKeyTask ContextKey = "task"

var file *os.File

func init() {
	os.MkdirAll("./logs", 0755)
	var err error
	file, err = os.OpenFile("./logs/server.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		fmt.Printf("Failed to start server: logger is dead   %v\n", err)
		os.Exit(1)
	}
}

func GetUserID(r *http.Request) (int, error) {
	email := r.Header.Get("X-User-Email")
	if email == "" {
		return 0, fmt.Errorf("Missing email")
	}
	
	client, err := db.SelectOrInsertClient(email)
	if err != nil {
		return 0, fmt.Errorf("Invalid email %v", err)
	}
	
	return client.Id, nil
}

type StatusWriter struct {
	http.ResponseWriter
	Status int
}

func (w *StatusWriter) WriteHeader(code int) {
	w.Status = code
	w.ResponseWriter.WriteHeader(code)
}

func MiddleWareCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "X-User-Email, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func MiddleWareLogger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		sw := &StatusWriter{ResponseWriter: w, Status: 200}

		next(sw, r)
		logStr := fmt.Sprintf("[%s] %s %s  Code: %v %v\n",
			time.Now().Format("15:04:05 02-01-2006"),
			r.Method,
			r.URL.Path,
			sw.Status,
			time.Since(start),
		)
		fmt.Print(logStr)
		fmt.Fprint(file, logStr)
	}
}

func MiddleWareCheckTableOwner(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tableID, err := strconv.Atoi(r.PathValue("table_id"))
		if err != nil {
			http.Error(w, "Bad ID", 400)
			return
		}

		table, err := db.SelectTable(tableID)
		if err != nil {
			http.Error(w, "db error", 500)
			return
		}
		

		user, err := GetUserID(r)
		
		if err != nil{
			http.Error(w, "email is missing or invalid", 400)
			return
		}
	
		if table == nil || table.User_id != user {
			http.Error(w, "Table not found", 404)
			return
		}

		ctx := context.WithValue(r.Context(), ContextKeyTable, table)

		next(w, r.WithContext(ctx))
	}
}

func MiddleWareGetCol(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		table := r.Context().Value(ContextKeyTable).(*Table)

		colId, err := strconv.Atoi(r.PathValue("col_id"))
		if err != nil {
			http.Error(w, "Bad ID", 400)
			return
		}

		var col *Column
		for _, i := range table.Cols {
			if colId == i.Id {
				col = i
				break
			}
		}
		if col == nil {
			http.Error(w, "Column not found", 404)
			return
		}

		ctx := context.WithValue(r.Context(), ContextKeyCol, col)

		next(w, r.WithContext(ctx))
	}
}

func MiddleWareGetTask(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		col := r.Context().Value(ContextKeyCol).(*Column)

		taskId, err := strconv.Atoi(r.PathValue("task_id"))

		if err != nil {
			http.Error(w, "Bad ID", 400)
			return
		}

		var task *Task

		for _, i := range col.Tasks {
			if taskId == i.Id {
				task = i
				break
			}
		}

		if task == nil {
			http.Error(w, "Task not found", 404)
			return
		}

		ctx := context.WithValue(r.Context(), ContextKeyTask, task)

		next(w, r.WithContext(ctx))
	}
}
