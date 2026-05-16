package model

type GoldPrice struct {
	Source    string  `json:"source"`
	Buy       float64 `json:"buy"`
	Sell      float64 `json:"sell"`
	Currency  string  `json:"currency"`
	Time      string  `json:"time"`
	IsChecked bool    `json:"is_checked"`
}
