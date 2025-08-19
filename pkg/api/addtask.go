package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"Final/pkg/db"
)

// Проверяем правильность даты
func checkDate(task *db.Task) (time.Time, error) {
	var t time.Time
	var err error
	if t, err = time.Parse(dateFormat, task.Date); err != nil {
		return t, fmt.Errorf("Неверно указан формат даты: %w", err)
	}
	return t, nil
}
func addTaskHandler(res http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodPost {
		writeJsonError(res, fmt.Errorf("Некорректный метод для добавления задачи"), http.StatusMethodNotAllowed)
		writeJsonError(res, fmt.Errorf("Некорректный метод, требуется POST"), http.StatusMethodNotAllowed)
		return
	}

	var task db.Task
	// тело запроса в task
	decode := json.NewDecoder(req.Body)
	if err := decode.Decode(&task); err != nil {
		log.Println("Ошибка декодирования данных:", err) // Логируем ошибку
		writeJsonError(res, fmt.Errorf("Ошибка декодирования данных"), http.StatusBadRequest)
		return
	}
	// проверка  title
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
	// добавляем task в БД
	id, err := db.AddTask(&task)
	if err != nil {
		writeJsonError(res, err, http.StatusInternalServerError)
		return
	}
	// возвращаем id task в json
	writeJson(res, map[string]string{"id": fmt.Sprint(id)})
}
