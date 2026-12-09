package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"go-authentication/database"
	"go-authentication/handlers"
	"go-authentication/middleware"
)

var templates *template.Template

func init() {

	templates = template.Must(template.ParseGlob(filepath.Join("templates", "*.html")))
}

func main() {

	// 1. Connect PostgreSQL (connection pool)
	pool, err := database.ConnectDB()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer pool.Close()

	// 2. Static files
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 3. Page routes
	http.HandleFunc("/", loginPage)
	http.HandleFunc("/login", loginPage)
	http.HandleFunc("/register", registerPage)
	http.HandleFunc("/profile", profilePage)
	http.HandleFunc("/logout", logoutPage)

	// 4. API routes
	http.HandleFunc("/api/register", handlers.RegisterUser(pool))
	http.HandleFunc("/api/login", handlers.LoginHandler(pool))
	http.Handle("/api/profile", middleware.AuthMiddleware(handlers.ProfileHandler(pool)))
	http.HandleFunc("/api/logout", logoutAPI)

	// 5. Start HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Go Authentication Application Started!")
	fmt.Printf("Server running at http://localhost:%s\n", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("Server failed:", err)
	}
}

// loginPage renders the login page.
func loginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	executeTemplate(w, "login.html", nil)
}

// registerPage renders the register page.
func registerPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	executeTemplate(w, "register.html", nil)
}

// profilePage renders the profile page.
func profilePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	executeTemplate(w, "profile.html", nil)
}

// logoutPage clears the client token and shows the logged out page.
func logoutPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	executeTemplate(w, "logout.html", nil)
}

// logoutAPI invalidates the session server-side (no-op for stateless JWT)
// and tells the client to remove the token.
func logoutAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"message":"Logged out successfully"}`)
}

func executeTemplate(w http.ResponseWriter, name string, data any) {

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}