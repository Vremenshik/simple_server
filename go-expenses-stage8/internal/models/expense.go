// === STAGE 8: expense.go — модуль учёта личных расходов ===
// [AUTO] Файл expense.go: учёт расходов, Stage 8
// package models
package models

// type Expense struct {
type Expense struct {
	ID           int64
	Amount       float64
	Description  string
	Date         string
	UserID       int64
	CategoryID   *int64
	CategoryName string
}
