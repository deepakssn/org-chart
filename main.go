package main

import (
	"log"
	"net/http"

	"orgchart-management-tool/database"
	"orgchart-management-tool/handlers"
)

func main() {
	// Connect to the database
	database.Connect()

	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Register handlers
	http.HandleFunc("/", handlers.ListOrgChartsHandler)
	http.HandleFunc("/orgchart/create", handlers.CreateOrgChartHandler)
	http.HandleFunc("/orgchart/delete/", handlers.DeleteOrgChartHandler)
	http.HandleFunc("/orgchart/edit/", handlers.ShowEditFormHandler)
	http.HandleFunc("/orgchart/update/", handlers.UpdateOrgChartHandler)
	http.HandleFunc("/orgchart/view/", handlers.ViewOrgChartHandler)

	// Start the server
	log.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
