package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cmps2242-finalproject/models"
)

type application struct {
	db *sql.DB
}

type envelope map[string]any

func NewApplication(db *sql.DB) *application {
	return &application{db: db}
}

/* ---------------- JSON HELPERS ---------------- */

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}
	js = append(js, '\n')

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(js)
	return err
}

/* ---------------- HANDLERS ---------------- */

func (app *application) HolidaysCurrentMonth(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	holidays, err := app.queryByMonth(now.Month(), now.Year())
	if err != nil {
		app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
		return
	}
	app.writeJSON(w, http.StatusOK, envelope{"holidays": holidays})
}

func (app *application) AllOccasions(w http.ResponseWriter, r *http.Request) {
	holidays, err := app.queryAllHolidays()
	if err != nil {
		app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
		return
	}

	occasions := []string{}
	for _, holiday := range holidays {
		occasions = append(occasions, holiday.Occasion)
	}

	app.writeJSON(w, http.StatusOK, envelope{"occasions": occasions})
}

func (app *application) AllDates(w http.ResponseWriter, r *http.Request) {
	holidays, err := app.queryAllHolidays()
	if err != nil {
		app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
		return
	}

	dates := make([]string, 0, len(holidays))
	for _, holiday := range holidays {
		dates = append(dates, holiday.Date)
	}
	app.writeJSON(w, http.StatusOK, envelope{"dates": dates})
}

func (app *application) AllDays(w http.ResponseWriter, r *http.Request) {
	holidays, err := app.queryAllHolidays()
	if err != nil {
		app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
		return
	}

	days := make([]string, 0, len(holidays))
	for _, holiday := range holidays {
		days = append(days, holiday.Day)
	}
	app.writeJSON(w, http.StatusOK, envelope{"days": days})
}

func (app *application) TodayHoliday(w http.ResponseWriter, r *http.Request) {
	today := time.Now().Format("2006-01-02")

	// For testing purposes, we set today to May 1, 2026, which is a holiday
	// today := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)

	var occasion, day string
	err := app.db.QueryRow(
		`SELECT day_of_week, occasion FROM public_holidays_2026 
		 WHERE holiday_date = $1`, today).Scan(&day, &occasion)
	if err != nil && err != sql.ErrNoRows {
		app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
		return
	}

	response := map[string]any{
		"today": today,
	}

	if err == sql.ErrNoRows {
		response["isHoliday"] = false
		response["message"] = "I know you need a break, but hold on a bit longer."
	} else {
		response["day"] = day
		response["holiday"] = occasion
		response["isHoliday"] = true
		response["message"] = "Congratulations. You deserve a break."
	}

	app.writeJSON(w, http.StatusOK, envelope{"result": response})
}

func (app *application) NextHoliday(w http.ResponseWriter, r *http.Request) {
	today := time.Now().Format("2006-01-02")

	// For testing purposes, we set today to December 27, 2026, the day after the last holiday of the year
	// today := time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC)

	row := app.db.QueryRow(
		`SELECT holiday_date, day_of_week, occasion FROM public_holidays_2026
         WHERE holiday_date > $1 ORDER BY holiday_date ASC LIMIT 1`,
		today,
	)

	var date time.Time
	var day, occasion string
	if err := row.Scan(&date, &day, &occasion); err != nil {
		if err == sql.ErrNoRows {
			app.writeJSON(w, http.StatusOK, envelope{
				"message": "There are no more holidays in 2026 after today.",
			})
			return
		}
		app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{
		"holiday": models.Holiday{
			Day:      day,
			Date:     date.Format("2006-01-02"),
			Occasion: occasion,
		},
	})
}

func (app *application) HolidaysNextMonth(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	year := now.Year()
	month := now.Month() + 1

	// For testing purposes, we set month to September to check for holidays in the next month
	// month := time.September

	if month > 12 {
		month = 1
		year++
	}
	holidays, err := app.queryByMonth(month, year)
	if err != nil {
		app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
		return
	}

	if len(holidays) == 0 {
		app.writeJSON(w, http.StatusOK, envelope{"message": "There are no holidays next month."})
		return
	} else {
		app.writeJSON(w, http.StatusOK, envelope{"holidays": holidays})
	}
}

func (app *application) HolidaysByYear(w http.ResponseWriter, r *http.Request) {
	yearPath := strings.TrimPrefix(r.URL.Path, "/holidays/year/")
	if yearPath == "" {
		app.writeJSON(w, http.StatusBadRequest, envelope{"error": "missing year parameter"})
		return
	}

	year, err := strconv.Atoi(yearPath)
	if err != nil {
		app.writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()})
		return
	}

	if year != 2026 {
		app.writeJSON(w, http.StatusNotFound, envelope{"error": "only year 2026 is available"})
		return
	}

	rows, err := app.db.Query(
		`SELECT day_of_week, holiday_date, occasion FROM public_holidays_2026
		 WHERE EXTRACT(YEAR FROM holiday_date) = $1 ORDER BY holiday_date ASC`,
		year)
	if err != nil {
		app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
		return
	}
	defer rows.Close()

	holidays := make([]map[string]any, 0)
	for rows.Next() {
		var date time.Time
		var day, occasion string
		if err := rows.Scan(&day, &date, &occasion); err != nil {
			app.writeJSON(w, http.StatusInternalServerError, envelope{"error": err.Error()})
			return
		}
		holiday := map[string]any{
			"Day":      day,
			"Date":     date.Format("2006-01-02"),
			"Year":     year,
			"Occasion": occasion,
		}
		holidays = append(holidays, holiday)
	}

	app.writeJSON(w, http.StatusOK, envelope{"result": holidays})
}

/* ---------------- DB HELPERS ---------------- */

func (app *application) queryAllHolidays() ([]models.Holiday, error) {
	rows, err := app.db.Query(`SELECT holiday_date, day_of_week, occasion FROM public_holidays_2026 ORDER BY holiday_date ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	holidays := make([]models.Holiday, 0)
	for rows.Next() {
		var holiday models.Holiday
		var date time.Time
		if err := rows.Scan(&date, &holiday.Day, &holiday.Occasion); err != nil {
			return nil, err
		}
		holiday.Date = date.Format("2006-01-02")
		holidays = append(holidays, holiday)
	}
	return holidays, rows.Err()
}

func (app *application) queryByMonth(month time.Month, year int) ([]models.Holiday, error) {
	rows, err := app.db.Query(
		`SELECT holiday_date, day_of_week, occasion FROM public_holidays_2026
         WHERE EXTRACT(MONTH FROM holiday_date) = $1 AND EXTRACT(YEAR FROM holiday_date) = $2
         ORDER BY holiday_date ASC`,
		int(month),
		year,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	holidays := make([]models.Holiday, 0)
	for rows.Next() {
		var holiday models.Holiday
		var date time.Time
		if err := rows.Scan(&date, &holiday.Day, &holiday.Occasion); err != nil {
			return nil, err
		}
		holiday.Date = date.Format("2006-01-02")
		holidays = append(holidays, holiday)
	}
	return holidays, rows.Err()
}
