package main

import (
	"log"
	"net/http"

	"cmps2242-finalproject/db"
	"cmps2242-finalproject/handlers"

	_ "github.com/lib/pq"
)

func main() {
	db, err := db.OpenDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := handlers.NewApplication(db)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /holidays/current-month", app.HolidaysCurrentMonth)
	mux.HandleFunc("GET /holidays/occasions", app.AllOccasions)
	mux.HandleFunc("GET /holidays/dates", app.AllDates)
	mux.HandleFunc("GET /holidays/days", app.AllDays)
	mux.HandleFunc("GET /holidays/today", app.TodayHoliday)
	mux.HandleFunc("GET /holidays/next", app.NextHoliday)
	mux.HandleFunc("GET /holidays/next-month", app.HolidaysNextMonth)
	mux.HandleFunc("GET /holidays/year/{year}", app.HolidaysByYear)

	log.Println("Starting server on :4000")
	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
