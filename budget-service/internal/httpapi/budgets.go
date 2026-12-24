package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"finance/budget-service/internal/budgets"

	"github.com/google/uuid"
)

const monthFormat = "2006-01"

type budgetResponse struct {
	CategoryID   string `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	Limit        int64  `json:"limit"`
	Spent        int64  `json:"spent"`
	Percent      int64  `json:"percent"`
}

type alertResponse struct {
	ID           string    `json:"id"`
	CategoryID   string    `json:"categoryId"`
	CategoryName string    `json:"categoryName"`
	Month        string    `json:"month"`
	Threshold    int       `json:"threshold"`
	Limit        int64     `json:"limit"`
	Spent        int64     `json:"spent"`
	CreatedAt    time.Time `json:"createdAt"`
	Read         bool      `json:"read"`
}

// list needs the month from the caller, who knows what day it is where the user
// lives. This service does not.
func (d Dependencies) list(w http.ResponseWriter, r *http.Request, userID string) {
	month, err := time.Parse(monthFormat, r.URL.Query().Get("month"))
	if err != nil || month.Year() < 1970 || month.Year() > 2100 {
		writeProblem(w, http.StatusBadRequest, "Some fields are invalid.", fieldProblem{"month", "must be a month such as 2026-12"})
		return
	}
	found, err := d.Budgets.Budgets(r.Context(), userID, month)
	if err != nil {
		d.failed(w, r, err)
		return
	}
	result := make([]budgetResponse, len(found)) // never null in the answer
	for i, b := range found {
		result[i] = budgetResponse{b.CategoryID, b.CategoryName, b.Limit, b.Spent, b.Percent()}
	}
	writeJSON(w, http.StatusOK, "application/json", result)
}

func (d Dependencies) set(w http.ResponseWriter, r *http.Request, userID string) {
	categoryID, ok := pathID(w, r, "categoryId")
	if !ok {
		return
	}
	var body struct {
		Limit int64 `json:"limit"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if body.Limit < 1 || body.Limit > budgets.MaxLimit {
		writeProblem(w, http.StatusBadRequest, "Some fields are invalid.", fieldProblem{"limit", "must be between 1 and 100000000000000"})
		return
	}
	err := d.Budgets.SetBudget(r.Context(), userID, categoryID, body.Limit)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, budgets.ErrCategory):
		writeProblem(w, http.StatusBadRequest, "Some fields are invalid.",
			fieldProblem{"categoryId", "must be one of your expense categories, and not archived"})
	default:
		d.failed(w, r, err)
	}
}

func (d Dependencies) remove(w http.ResponseWriter, r *http.Request, userID string) {
	categoryID, ok := pathID(w, r, "categoryId")
	if !ok {
		return
	}
	if err := d.Budgets.DeleteBudget(r.Context(), userID, categoryID); err != nil {
		d.failed(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d Dependencies) alerts(w http.ResponseWriter, r *http.Request, userID string) {
	unread := r.URL.Query().Get("unread")
	if unread != "" && unread != "true" && unread != "false" {
		writeProblem(w, http.StatusBadRequest, "Some fields are invalid.", fieldProblem{"unread", "must be true or false"})
		return
	}
	found, err := d.Budgets.Alerts(r.Context(), userID, unread == "true")
	if err != nil {
		d.failed(w, r, err)
		return
	}
	result := make([]alertResponse, len(found))
	for i, a := range found {
		result[i] = alertResponse{a.ID, a.CategoryID, a.CategoryName, a.Month.Format(monthFormat), a.Threshold, a.Limit, a.Spent, a.CreatedAt, a.Read}
	}
	writeJSON(w, http.StatusOK, "application/json", result)
}

func (d Dependencies) readAlert(w http.ResponseWriter, r *http.Request, userID string) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := d.Budgets.MarkAlertRead(r.Context(), userID, id); err != nil {
		d.failed(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pathID reads a UUID from the address. If there is none, it answers the
// request and returns false.
func pathID(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "Some fields are invalid.", fieldProblem{name, "must be a UUID"})
		return "", false
	}
	return id.String(), true
}

// readJSON decodes exactly one JSON object with only known fields. If that
// fails, it answers the request and returns false.
func readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeProblem(w, http.StatusBadRequest, "The Content-Type must be application/json.")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)) // 16 KiB
	decoder.DisallowUnknownFields()
	err = decoder.Decode(target)
	if err == nil {
		// Anything after the first value is a mistake.
		if _, err = decoder.Token(); err == io.EOF {
			return true
		}
	}
	writeProblem(w, http.StatusBadRequest, "The body must be one valid JSON object with only known fields.")
	return false
}
