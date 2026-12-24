// === STAGE 8: user.go — модуль учёта личных расходов ===
// [AUTO] Файл user.go: учёт расходов, Stage 8
// package models
package models

// type User struct {
type User struct {
	ID           int64
	Email        string
	PasswordHash string
}
