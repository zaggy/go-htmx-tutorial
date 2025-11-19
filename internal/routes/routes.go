package routes

import (
	"html/template"
	"log"
	"net/http"
)

var (
	templates *template.Template
)

func RegisterRoutes() error {
	var err error
	templates, err = template.ParseGlob("internal/templates/*.html")
	if err != nil {
		return err
	}
	// Register routes
	http.HandleFunc("/home", homeHandler)
	http.HandleFunc("/products", productsHandler)
	// Register root route
	http.HandleFunc("/", rootHandler)
	return nil
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	data := struct {
		PageTitle string
	}{
		PageTitle: "Warehouse Management Application - Home",
	}

	err := templates.ExecuteTemplate(w, "home.html", data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		log.Println("Template rendering error:", err)
	}
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	data := struct {
		PageTitle string
		Products  []string
	}{
		PageTitle: "Warehouse Management Application - Products",
		Products:  []string{"UltraTech Wireless Mouse", "Quantum Mechanical Keyboard", "AeroFlex Ergonomic Office Chair"},
	}

	err := templates.ExecuteTemplate(w, "products.html", data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		log.Println("Template rendering error:", err)
	}
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	data := struct {
		UserName string
	}{
		UserName: "zaggy",
	}
	err := templates.ExecuteTemplate(w, "layout.html", data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		log.Println("Template rendering error:", err)
	}
}
