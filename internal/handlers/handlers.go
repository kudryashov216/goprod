package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"secure-service/internal/auth"
	"secure-service/internal/data"
	"secure-service/internal/dbase"
	"secure-service/internal/handlers/responser"
	"secure-service/internal/models"
	"secure-service/middleware"
	"secure-service/statustemplate"
)

func RegisterHandler(rw http.ResponseWriter, r *http.Request) {

	var (
		bodyRegistReq models.RegisterRequest
	)

	if r.Method != http.MethodPost {
		status := statustemplate.MethodNotAllowed405()
		responser.SendErrorResponse(rw, status)
		return
	}

	err := data.ParseJSONRequest(r, &bodyRegistReq)

	if err != nil {
		status := statustemplate.InternalServerError500()
		responser.SendErrorResponse(rw, status)
		return
	}

	if !data.ValidateRegisterRequest(&bodyRegistReq) {
		status := statustemplate.BadRequest400()
		responser.SendErrorResponse(rw, status)
		return
	}

	ok, err := dbase.UserExistsByEmail(bodyRegistReq.Email)

	if err != nil && err != sql.ErrNoRows {
		status := statustemplate.InternalServerError500()
		responser.SendErrorResponse(rw, status)
		return
	}

	switch ok {
	case false:

		newUser, err := dbase.CreateUser(&bodyRegistReq)

		if err != nil {
			log.Printf("Error: %s\n", err.Error())
			responser.SendErrorResponse(rw, statustemplate.InternalServerError500())
			return
		}

		token, err := auth.GenerateToken(newUser)

		if err != nil {
			log.Printf("Error: %s\n", err.Error())
			responser.SendErrorResponse(rw, statustemplate.InternalServerError500())
			return
		}

		resp := models.NewAuthResponse(&token, newUser)
		responser.SendJSONResponse(rw, resp, statustemplate.Created201())

	case true:
		responser.SendErrorResponse(rw, statustemplate.CreatedNewStatus(409, "Conflict"))
		return
	}

}

// LoginHandler обрабатывает вход пользователя
func LoginHandler(rw http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		responser.SendErrorResponse(rw, statustemplate.MethodNotAllowed405())
		return
	}

	login := models.LoginRequest{}

	err := data.ParseJSONRequest(r, &login)

	if err != nil {
		log.Printf("%s\n", err.Error())
		responser.SendErrorResponse(rw, statustemplate.InternalServerError500())
		return
	}

	err = data.ValidateLoginRequest(&login)

	if err != nil {
		log.Printf("%s\n", err.Error())
		responser.SendErrorResponse(rw, statustemplate.CreatedNewStatus(401, "Invalid email or password"))
		return
	}

	user, err := dbase.GetUserByEmail(login.Email)

	if err != nil {
		log.Printf("%s\n", err.Error())
		responser.SendErrorResponse(rw, statustemplate.InternalServerError500())
		return
	}

	if !auth.CheckPassword(login.Password, user.PasswordHash) {
		log.Printf("Invalid email or password\n")
		responser.SendErrorResponse(rw, statustemplate.CreatedNewStatus(401, "Invalid email or password"))
		return
	}

	token, err := auth.GenerateToken(user)

	if err != nil {
		log.Printf("%s\n", err.Error())
		responser.SendErrorResponse(rw, statustemplate.InternalServerError500())
		return
	}

	resp := models.NewAuthResponse(&token, user)
	responser.SendJSONResponse(rw, &resp, statustemplate.OK200())

}

// ProfileHandler возвращает профиль текущего пользователя
func ProfileHandler(rw http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		responser.SendErrorResponse(rw, statustemplate.MethodNotAllowed405())
		return
	}

	id, ok := middleware.GetUserIDFromContext(r)

	if !ok {
		responser.SendErrorResponse(rw, statustemplate.InternalServerError500())
		return
	}

	user, err := dbase.GetUserByID(id)

	if err != nil {
		responser.SendErrorResponse(rw, statustemplate.NotFound404())
		return
	}

	responser.SendJSONResponse(rw, user, statustemplate.OK200())

}

// HealthHandler проверяет состояние сервиса
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем подключение к БД
	if dbase.DB != nil {
		if err := dbase.DB.Ping(); err != nil {
			http.Error(w, "Database connection failed", http.StatusServiceUnavailable)
			return
		}
	}

	// Возвращаем статус OK
	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"status":  "ok",
		"message": "Service is running",
	}
	json.NewEncoder(w).Encode(response)
}
