package dbase

import (
	"database/sql"
	"fmt"
	"secure-service/internal/auth"
	"secure-service/internal/dbase/tables"
	"secure-service/internal/models"
	"secure-service/internal/othermethods"

	_ "github.com/lib/pq"
)

// Глобальная переменная для подключения к БД
var DB *sql.DB

// InitDB инициализирует подключение к базе данных
func InitDB() error {

	var err error

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		othermethods.GetEnv("DB_HOST", "localhost"),
		othermethods.GetEnv("DB_PORT", "5432"),
		othermethods.GetEnv("DB_USER", "postgres"),
		othermethods.GetEnv("DB_PASSWORD", "postgres"),
		othermethods.GetEnv("DB_NAME", "secure_service"),
	)

	DB, err = sql.Open("postgres", connStr)

	if err != nil {
		return fmt.Errorf("Failed to open database: %v", err)
	}

	if err := DB.Ping(); err != nil {
		return fmt.Errorf("Failed to ping database: %v", err)
	}

	if err = tables.CreatePredefinedTables(DB); err != nil {
		return fmt.Errorf("Error creating predefined tables in the database: %v", err)
	}

	return nil

}

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}

// CreateUser создает нового пользователя в базе данных
func CreateUser(reqUser *models.RegisterRequest) (*models.User, error) {

	hashPassword, err := auth.HashPassword(reqUser.Password)

	if err != nil {
		return nil, err
	}

	db := GetDB()

	row := db.QueryRow(
		`INSERT INTO users 
			(email, username, password_hash) 
		VALUES 
			($1, $2, $3) 
		RETURNING 
			id, email,username,password_hash,created_at`,
		reqUser.Email,
		reqUser.Username,
		hashPassword,
	)

	user := models.User{}

	err = row.Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.CreatedAt)

	return &user, err

}

// GetUserByEmail находит пользователя по email
func GetUserByEmail(email string) (*models.User, error) {

	db := GetDB()

	row := db.QueryRow(
		`SELECT * 
		FROM 
			users 
		WHERE 
			email = $1`,
		email,
	)

	user := models.User{}

	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	return &user, err

}

// GetUserByID находит пользователя по ID
func GetUserByID(userID int) (*models.User, error) {

	var user models.User

	db := GetDB()

	result := db.QueryRow(
		`SELECT
			id,
			email,
			username,
			created_at
		FROM
			users
		WHERE
			id = $1`,
		userID,
	)

	err := result.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.CreatedAt,
	)

	return &user, err

}

// UserExistsByEmail проверяет, существует ли пользователь с данным email
func UserExistsByEmail(email string) (bool, error) {

	var ok bool

	db := GetDB()
	result := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", email)

	err := result.Scan(&ok)

	return ok, err

}

func GetDB() *sql.DB {
	return DB
}
