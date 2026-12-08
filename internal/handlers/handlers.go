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

	// TODO: Реализуйте регистрацию пользователя
	//
	// Пошаговый план:
	// 1. Распарсите JSON из тела запроса в структуру RegisterRequest
	// 2. Проведите валидацию данных (email, username, password)
	// 3. Проверьте, что пользователь с таким email не существует
	// 4. Захешируйте пароль с помощью функции HashPassword()
	// 5. Создайте пользователя в БД с помощью CreateUser()
	// 6. Сгенерируйте JWT токен с помощью GenerateToken()
	// 7. Верните ответ с токеном и данными пользователя
	//
	// Подсказки:
	// - Используйте json.NewDecoder(r.Body).Decode() для парсинга JSON
	// - Проверьте что все обязательные поля заполнены
	// - При ошибках возвращайте соответствующие HTTP статусы
	// - 400 для невалидных данных, 409 для дубликатов, 500 для внутренних ошибок
	// - Не забудьте установить Content-Type: application/json для ответа

}

// LoginHandler обрабатывает вход пользователя
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	http.Error(w, "Login not implemented", http.StatusNotImplemented)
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
