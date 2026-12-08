package main

import (
	"fmt"
	"log"
	"net/http"
	"secure-service/internal/auth"
	"secure-service/internal/dbase"
	"secure-service/internal/handlers"
	"secure-service/internal/othermethods"
	"secure-service/middleware"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	auth.InitAuth()

	if err := dbase.InitDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer dbase.CloseDB()

	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/profile", middleware.AuthMiddleware(handlers.ProfileHandler))
	http.HandleFunc("/health", handlers.HealthHandler)

	port := othermethods.GetEnv("SERVER_PORT", "8080")

	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📝 Register: POST http://localhost:%s/register", port)
	log.Printf("🔐 Login: POST http://localhost:%s/login", port)
	log.Printf("👤 Profile: GET http://localhost:%s/profile (requires token)", port)
	log.Printf("❤️  Health: GET http://localhost:%s/health", port)

	host := fmt.Sprintf(":%s", port)
	log.Fatal(http.ListenAndServe(host, nil))

}
