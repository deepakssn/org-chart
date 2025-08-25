package handlers

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"orgchart-management-tool/database"
	"orgchart-management-tool/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ListOrgChartsHandler(w http.ResponseWriter, r *http.Request) {
	collection := database.DB.Collection("org_charts")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, "Failed to fetch org charts", http.StatusInternalServerError)
		log.Println("Failed to find documents:", err)
		return
	}
	defer cursor.Close(ctx)

	var charts []models.OrgChart
	if err = cursor.All(ctx, &charts); err != nil {
		http.Error(w, "Failed to parse org charts", http.StatusInternalServerError)
		log.Println("Failed to decode documents:", err)
		return
	}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Failed to parse template", http.StatusInternalServerError)
		log.Println("Failed to parse template:", err)
		return
	}

	data := map[string]interface{}{
		"Charts": charts,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Failed to execute template", http.StatusInternalServerError)
		log.Println("Failed to execute template:", err)
		return
	}
}

func CreateOrgChartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	chart := models.OrgChart{
		ID:    primitive.NewObjectID(),
		Title: r.FormValue("title"),
		Data:  r.FormValue("data"),
	}

	collection := database.DB.Collection("org_charts")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, chart)
	if err != nil {
		http.Error(w, "Failed to save org chart", http.StatusInternalServerError)
		log.Println("Failed to insert document:", err)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func ShowEditFormHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/orgchart/edit/")
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid org chart ID", http.StatusBadRequest)
		return
	}

	collection := database.DB.Collection("org_charts")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var chart models.OrgChart
	err = collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&chart)
	if err != nil {
		http.Error(w, "Org chart not found", http.StatusNotFound)
		log.Println("Failed to find document:", err)
		return
	}

	tmpl, err := template.ParseFiles("templates/edit.html")
	if err != nil {
		http.Error(w, "Failed to parse template", http.StatusInternalServerError)
		log.Println("Failed to parse template:", err)
		return
	}

	err = tmpl.Execute(w, chart)
	if err != nil {
		http.Error(w, "Failed to execute template", http.StatusInternalServerError)
		log.Println("Failed to execute template:", err)
		return
	}
}

func UpdateOrgChartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/orgchart/update/")
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid org chart ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	update := bson.M{
		"$set": bson.M{
			"title": r.FormValue("title"),
			"data":  r.FormValue("data"),
		},
	}

	collection := database.DB.Collection("org_charts")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = collection.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		http.Error(w, "Failed to update org chart", http.StatusInternalServerError)
		log.Println("Failed to update document:", err)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func ViewOrgChartHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/orgchart/view/")
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid org chart ID", http.StatusBadRequest)
		return
	}

	collection := database.DB.Collection("org_charts")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var chart models.OrgChart
	err = collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&chart)
	if err != nil {
		http.Error(w, "Org chart not found", http.StatusNotFound)
		log.Println("Failed to find document:", err)
		return
	}

	tmpl, err := template.ParseFiles("templates/view.html")
	if err != nil {
		http.Error(w, "Failed to parse template", http.StatusInternalServerError)
		log.Println("Failed to parse template:", err)
		return
	}

	err = tmpl.Execute(w, chart)
	if err != nil {
		http.Error(w, "Failed to execute template", http.StatusInternalServerError)
		log.Println("Failed to execute template:", err)
		return
	}
}

func DeleteOrgChartHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/orgchart/delete/")
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid org chart ID", http.StatusBadRequest)
		return
	}

	collection := database.DB.Collection("org_charts")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = collection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		http.Error(w, "Failed to delete org chart", http.StatusInternalServerError)
		log.Println("Failed to delete document:", err)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
