package models

type Country struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	ISO2           string `json:"iso2"`
	ISO3           string `json:"iso3"`
	PhoneCode      string `json:"phonecode"`
	Currency       string `json:"currency"`
	CurrencyName   string `json:"currency_name"`
	CurrencySymbol string `json:"currency_symbol"`
	Capital        string `json:"capital"`
	Region         string `json:"region"`
	Nationality    string `json:"nationality"`
}
