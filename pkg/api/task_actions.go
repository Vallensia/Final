package api

import (
	"Final/pkg/db"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func getTaskHandler(res http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodGet {
		writeJsonError(res, fmt.Errorf("Некорректный метод, требуется GET"), http.StatusMethodNotAllowed)
		return
	}

	id := req.URL.Query().Get("id")
	if id == "" {
		writeJsonError(res, fmt.Errorf("Не указан идентификатор"), http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeJsonError(res, err, http.StatusInternalServerError)
		return
	}
	writeJson(res, task)
}

func updateTaskHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPut {
		writeJsonError(res, fmt.Errorf("Некорректный метод, требуется GET"), http.StatusMethodNotAllowed)
		writeJsonError(res, fmt.Errorf("Некорректный метод, требуется PUT"), http.StatusMethodNotAllowed)
		return
	}

	var task db.Task
	//  тело запроса в task
	decode := json.NewDecoder(req.Body)
	if err := decode.Decode(&task); err != nil {
		writeJsonError(res, fmt.Errorf("Ошибка декодирования данных"), http.StatusBadRequest)
		return
	}
	// проверка поля title
	if task.Title == "" {
		writeJsonError(res, fmt.Errorf("Поле title не может быть пустым"), http.StatusBadRequest)
		return
	}
	// проверка даты и формата
	now := time.Now()
	if task.Date == "" || task.Date == now.Format(dateFormat) {
		task.Date = now.Format(dateFormat)
	} else {
		t, err := checkDate(&task)
		if err != nil {
			writeJsonError(res, err, http.StatusBadRequest)
			return
		}
		if task.Repeat != "" {
			next, err := NextDate(time.Now(), task.Date, task.Repeat)
			if err != nil {
				writeJsonError(res, err, http.StatusBadRequest)
				return
			}
			task.Date = next
		} else if t.Before(now) {
			// если повторения нет и дата прошла, то ставим текущую
			task.Date = now.Format(dateFormat)
		}
	}
	// Обновляем task в БД
	err := db.UpdateTask(&task)
	if err != nil {
		writeJsonError(res, err, http.StatusBadRequest)
		return
	}
	writeJson(res, map[string]string{})
}

func deleteTaskHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodDelete {
		writeJsonError(res, fmt.Errorf("Некорректный метод, требуется DELETE"), http.StatusMethodNotAllowed)
		return
	}

	id := req.URL.Query().Get("id")
	if id == "" {
		writeJsonError(res, fmt.Errorf("Не указан id"), http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJsonError(res, err, http.StatusBadRequest)
		return
	}

	writeJson(res, map[string]string{})
}

func checkMarkHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		writeJsonError(res, fmt.Errorf("Некорректный метод, требуется POST"), http.StatusMethodNotAllowed)
		return
	}

	id := req.URL.Query().Get("id")
	if id == "" {
		writeJsonError(res, fmt.Errorf("Не указан id"), http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)

	if err != nil {
		writeJsonError(res, err, http.StatusBadRequest)
		return
	}

	if len(task.Repeat) == 0 {
		err := db.DeleteTask(id)
		if err != nil {
			writeJsonError(res, err, http.StatusBadRequest)
			return
		}
		writeJson(res, map[string]string{})

	} else {
		date, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeJsonError(res, err, http.StatusBadRequest)
			return
		}

		err = db.UpdateDate(id, date)
		if err != nil {
			writeJsonError(res, err, http.StatusBadRequest)
			return
		}
		writeJson(res, map[string]string{})
	}
}
