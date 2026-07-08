	package api

import (
	"encoding/json"
	"go_final_project/pkg/db"
	"net/http"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`
		SELECT id, date, title, comment, repeat
		FROM scheduler
		ORDER BY date
		LIMIT 50`)
	if err != nil {
		writeJSON(w, ErrorResp{Error: err.Error()})
		return
	}
	defer rows.Close()

	tasks := []*db.Task{}

	for rows.Next() {
		var t db.Task
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			writeJSON(w, ErrorResp{Error: err.Error()})
			return
		}
		tasks = append(tasks, &t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TasksResp{
		Tasks: tasks,
	})
}