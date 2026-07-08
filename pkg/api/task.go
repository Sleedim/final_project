package api

import (
	"encoding/json"
	"go_final_project/pkg/db"
	"net/http"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	writeJSON(w, task)
}
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, ErrorResp{Error: err.Error()})
		return
	}

	if task.ID == "" {
		writeJSON(w, ErrorResp{Error: "Не указан идентификатор"})
		return
	}

	if task.Title == "" {
		writeJSON(w, ErrorResp{Error: "Не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, ErrorResp{Error: err.Error()})
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, ErrorResp{Error: "Задача не найдена"})
		return
	}

	writeJSON(w, map[string]any{})
}
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, ErrorResp{Error: "Не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, ErrorResp{Error: "Задача не найдена"})
		return
	}

	writeJSON(w, map[string]any{})
}