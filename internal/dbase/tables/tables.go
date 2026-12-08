package tables

import (
	"database/sql"
	"os"
	"path"
	"secure-service/internal/othermethods"
	"strings"
)

func CreatePredefinedTables(db *sql.DB) error {

	var (
		pathToInitSQL = othermethods.GetEnv("INIT_SQL", "")
		splitPath     = strings.Split(pathToInitSQL, "_")
		validPathOS   = path.Join(splitPath...)
	)

	result, _ := os.ReadFile(validPathOS)

	query := string(result)
	_, err := db.Exec(query)

	return err

}
