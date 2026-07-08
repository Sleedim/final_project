package api

import (
	"go_final_project/pkg/db"
	"net/http"
	"time"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, ErrorResp{Error: "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, ErrorResp{Error: "Задача не найдена"})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, ErrorResp{Error: err.Error()})
			return
		}
		writeJSON(w, map[string]any{})
		return
	}

	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, ErrorResp{Error: err.Error()})
		return
	}

	if err := db.UpdateDate(id, next); err != nil {
		writeJSON(w, ErrorResp{Error: err.Error()})
		return
	}

	writeJSON(w, map[string]any{})
}