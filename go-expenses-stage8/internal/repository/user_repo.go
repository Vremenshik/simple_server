// === STAGE 8: user_repo.go — модуль учёта личных расходов ===
// [AUTO] Файл user_repo.go: учёт расходов, Stage 8
// package repository
package repository

// import (
import (
	"database/sql"
	"go-expenses-stage8/internal/models"
)

// type UserRepository struct {
type UserRepository struct {
	db *sql.DB
}

// func NewUserRepository(db *sql.DB) *UserRepository {
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// func (r *UserRepository) Create(email, hash string) (int64, ...
func (r *UserRepository) Create(email, hash string) (int64, error) {
	res, err := r.db.Exec("INSERT INTO users (email, password_hash) VALUES (?, ?)", email, hash)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// func (r *UserRepository) GetByEmail(email string) (*models.U...
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow("SELECT id, email, password_hash FROM users WHERE email = ?", email).
		Scan(&u.ID, &u.Email, &u.PasswordHash)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
