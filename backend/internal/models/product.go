package models

import "time"

// CatalogProduct citeste din view-ul catalog: doar produse active,
// cu pretul final deja calculat.
type CatalogProduct struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	CategoryID      int64     `json:"category_id"`
	ImageURL        *string   `json:"image_url"`
	FullPriceBani   int64     `json:"full_price_bani"`
	DiscountPercent int       `json:"discount_percent"`
	PriceBani       int64     `json:"price_bani"`
	Stock           int       `json:"stock"`
	AvgRating       float64   `json:"avg_rating"`
	ReviewCount     int64     `json:"review_count"`
	CreatedAt       time.Time `json:"created_at"`
}

func (CatalogProduct) TableName() string {
	return "catalog"
}
