package models

type GraphQLRequest struct {
	Query string `json:"query"`
}

type GraphQLResponse struct {
	Data struct {
		FilterCategory []Category `json:"filterCategory"`
		FilterProduct  []Product  `json:"filterProduct"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors,omitempty"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	StatusID int     `json:"statusId"`
	Category struct {
		ID int `json:"id"`
	} `json:"category"`
}

type YMLCatalog struct {
	Date   string    `yaml:"date"`
	Shop   YMLShop   `yaml:"shop"`
	Offers YMLOffers `yaml:"offers"`
}

type YMLShop struct {
	Name       string        `yaml:"name"`
	Company    string        `yaml:"company"`
	URL        string        `yaml:"url"`
	Categories []YMLCategory `yaml:"categories"`
}

type YMLCategory struct {
	ID   int    `yaml:"id"`
	Name string `yaml:"name"`
}

type YMLOffers struct {
	Offer []YMLOffer `yaml:"offer"`
}

type YMLOffer struct {
	ID          int     `yaml:"id"`
	Name        string  `yaml:"name"`
	Description string  `yaml:"description"`
	Price       float64 `yaml:"price"`
	CategoryID  int     `yaml:"categoryId"`
	Picture     string  `yaml:"picture,omitempty"`
	Available   bool    `yaml:"available"`
}
