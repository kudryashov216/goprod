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

	// TODO: Реализуйте авторизацию пользователя
	//
	// Пошаговый план:
	// 1. Распарсите JSON из тела запроса в структуру LoginRequest
	// 2. Проведите базовую валидацию (email и password не пустые)
	// 3. Найдите пользователя по email с помощью GetUserByEmail()
	// 4. Проверьте пароль с помощью CheckPassword()
	// 5. Сгенерируйте JWT токен с помощью GenerateToken()
	// 6. Верните ответ с токеном и данными пользователя
	//
	// Важные моменты безопасности:
	// - При неверном email или пароле возвращайте одинаковое сообщение
	//   "Invalid email or password" чтобы не раскрывать существование email
	// - Используйте HTTP статус 401 для неверных учетных данных
	// - Не возвращайте password_hash в ответе

}

// ProfileHandler возвращает профиль текущего пользователя
func ProfileHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Реализуйте получение профиля пользователя
	//
	// Пошаговый план:
	// 1. Получите ID пользователя из контекста с помощью GetUserIDFromContext()
	// 2. Загрузите данные пользователя из БД с помощью GetUserByID()
	// 3. Верните данные пользователя в JSON формате
	//
	// Примечания:
	// - Этот обработчик вызывается только после AuthMiddleware
	// - Контекст уже должен содержать userID
	// - Если пользователь не найден - верните 404
	// - Не включайте password_hash в ответ

	http.Error(w, "Profile not implemented", http.StatusNotImplemented)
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
