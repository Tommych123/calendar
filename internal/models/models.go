package models

// Event — структура события
type Event struct {
	ID          int    `json:"id"`
	UserID      int    `json:"user_id"`
	Date        string `json:"date"`
	Title       string `json:"title"`
	StartAt     string `json:"start_at,omitempty"`
	HasReminder bool   `json:"has_reminder,omitempty"`
	RemindAt    string `json:"remind_at,omitempty"`
}

// CreateEventRequest — тело запроса для создания события
type CreateEventRequest struct {
	UserID      int    `json:"user_id"`
	Date        string `json:"date"`
	Title       string `json:"title"`
	StartAt     string `json:"start_at,omitempty"`
	HasReminder bool   `json:"has_reminder,omitempty"`
	RemindAt    string `json:"remind_at,omitempty"`
}

// UpdateEventRequest — тело запроса для обновления события
type UpdateEventRequest struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Date        string  `json:"date"`
	StartAt     string  `json:"start_at,omitempty"`
	HasReminder *bool   `json:"has_reminder,omitempty"`
	RemindAt    *string `json:"remind_at,omitempty"`
}

// DeleteEventRequest — тело запроса для удаления события
type DeleteEventRequest struct {
	ID int `json:"id"`
}

// SuccessResponse — успешный JSON ответ
type SuccessResponse struct {
	Result string `json:"result"`
}

// ErrorResponse — ответ с ошибкой
type ErrorResponse struct {
	Error string `json:"error"`
}

// EventsResponse — JSON ответ со списком событий
type EventsResponse struct {
	Result []Event `json:"result"`
}
