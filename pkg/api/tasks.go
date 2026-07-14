package api

import (
	"fmt"
	"net/http"

	"go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(
			w,
			http.StatusMethodNotAllowed,
			fmt.Errorf("unsupported method"),
		)
		return
	}

	tasks, err := db.Tasks(50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	respondJSON(
		w,
		http.StatusOK,
		TasksResp{Tasks: tasks},
	)
}
