package bot

type BotDTO struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	AverageScore int    `json:"averageScore"`
	Avatar       string `json:"avatar"`
}
