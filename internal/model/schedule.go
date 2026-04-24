package model

type Shedule struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Date        string `json:"date"`
	IsImportant bool   `json:"is_important"`
}
