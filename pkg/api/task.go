package api

import (
	"Final/pkg/db"
	"net/http"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// Получаем список ближайших задач
func tasksHandler(res http.ResponseWriter, req *http.Request) {
	tasks, err := db.Tasks(10)
	if err != nil {
		writeJsonError(res, err, http.StatusBadRequest)
		return
	}
	writeJson(res, TasksResp{
		Tasks: tasks,
	})
}
