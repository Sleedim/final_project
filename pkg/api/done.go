package api

import (
	"fmt"
	"net/http"
	"time"

	"go_final_project/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(
			w,
			http.StatusMethodNotAllowed,
			fmt.Errorf("unsupported method"),
		)
		return
	}

	id := r.FormValue("id")

	if id == "" {
		writeError(
			w,
			http.StatusBadRequest,
			fmt.Errorf("не указан идентификатор"),
		)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(
			w,
			http.StatusNotFound,
			fmt.Errorf("задача не найдена"),
		)
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}

		respondJSON(w, http.StatusOK, map[string]any{})
		return
	}

	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := db.UpdateDate(id, next); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{})
}
