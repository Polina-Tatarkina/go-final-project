package api

import "net/http"

func taskHandler(w http.ResponseWriter, r *http.Request) {
	method := r.Method

	switch method {
	case http.MethodPost:
		addTaskHandler(w, r)

	case http.MethodGet:
		getTaskHandler(w, r)

	case http.MethodPut:
		editTaskHandler(w, r)

	case http.MethodDelete:
		deleteTaskHandler(w, r)

	default:
		writeJSON(
			w,
			http.StatusMethodNotAllowed,
			map[string]string{"error": "метод не поддерживается"},
		)
	}
}
