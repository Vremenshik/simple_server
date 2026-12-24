// === STAGE 8: stats.go — модуль учёта личных расходов ===
// [AUTO] Файл stats.go: учёт расходов, Stage 8
// package models
package models

// type CategoryStat struct {
type CategoryStat struct {
	Name  string  `json:"name"`
	Total float64 `json:"total"`
}

// type MonthStat struct {
type MonthStat struct {
	Month string  `json:"month"`
	Total float64 `json:"total"`
}
