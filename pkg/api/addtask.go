package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-final-project/pkg/db"
)

// addTaskHandler обрабатывает POST-запрос на создание новой задачи.
// Ожидает JSON с данными задачи, валидирует их и сохраняет в базе данных.
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// Разбор JSON из тела запроса
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]string{"error": fmt.Sprintf("ошибка разбора json: %v", err)},
		)
		return
	}

	// Проверка заголовка задачи
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]string{"error": "не указан заголовок задачи"},
		)
		return
	}

	// Приведение даты задачи к корректному виду
	if err := normalizeTaskDate(&task); err != nil {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]string{"error": err.Error()},
		)
		return
	}

	// Сохранение задачи в базе данных
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]string{"error": fmt.Sprintf("ошибка сохранения: %v", err)},
		)
		return
	}

	// Возврат идентификатора созданной задачи
	writeJSON(
		w,
		http.StatusOK,
		map[string]string{"id": strconv.FormatInt(id, 10)},
	)
}

// normalizeTaskDate приводит дату задачи к корректному состоянию.
// - Если дата не указана, устанавливается текущая дата
// - Проверяется формат YYYYMMDD
// - Если дата в прошлом, учитывается правило повторения
func normalizeTaskDate(task *db.Task) error {
	const layout = DateLayout

	currentTime := time.Now()

	// Очистка и нормализация даты
	task.Date = strings.TrimSpace(task.Date)
	if task.Date == "" {
		task.Date = currentTime.Format(layout)
	}

	parsedDate, err := time.Parse(layout, task.Date)
	if err != nil {
		return errors.New("дата должна быть в формате 20060102")
	}

	repeatRule := strings.TrimSpace(task.Repeat)
	var nextDate string

	// Вычисление следующей даты при наличии правила повторения
	if repeatRule != "" {
		nextDate, err = NextDate(currentTime, task.Date, repeatRule)
		if err != nil {
			return fmt.Errorf("некорректное правило повторения: %w", err)
		}
	}

	// Если дата в прошлом — корректируем
	if currentTime.Format(layout) > parsedDate.Format(layout) {
		if repeatRule == "" {
			task.Date = currentTime.Format(layout)
		} else {
			task.Date = nextDate
		}
	}

	return nil
}
