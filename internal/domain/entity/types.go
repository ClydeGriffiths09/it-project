package entity

import (
	"encoding/json"
	"time"
)

type Category struct {
	ID       int64  `db:"id" json:"id"`
	Name     string `db:"name" json:"name"`
	Position int    `db:"position" json:"position"`
}

type DishFilter struct {
	CategoryID   int64
	Status       string
	Search, Sort string
	Page, Limit  int
}

type Dish struct {
	ID              int64             `json:"id"`
	CategoryID      *int64            `json:"category_id"`
	Name            *string           `json:"name"`
	Description     *string           `json:"description"`
	PortionWeight   *float64          `json:"portion_weight"`
	Price           *float64          `json:"price"`
	FinalPrice      float64           `json:"final_price"`
	IsSignature     *bool             `json:"is_signature"`
	Photos          json.RawMessage   `json:"photos"`
	Ingredients     *[]DishIngredient `json:"ingredients,omitempty"`
	Allergens       json.RawMessage   `json:"allergens,omitempty"`
	Nutrition       *Nutrition        `json:"nutrition,omitempty"`
	ManualNutrition *Nutrition        `json:"manual_nutrition,omitempty"`
	Promotions      json.RawMessage   `json:"promotions"`
	IsArchived      *bool             `json:"is_archived,omitempty"`
	StoppedUntil    *time.Time        `json:"stopped_until,omitempty"`
	CreatedAt       *time.Time        `json:"created_at,omitempty"`
	SignatureSince  *time.Time        `json:"signature_since,omitempty"`
}

type DishIngredient struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
}

type Nutrition struct {
	IsManual      bool     `json:"is_manual"`
	Calories      *float64 `json:"calories"`
	Protein       *float64 `json:"protein"`
	Fat           *float64 `json:"fat"`
	Carbohydrates *float64 `json:"carbohydrates"`
}

type Page struct {
	Items []Dish `json:"items"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

type Home struct {
	Restaurant      json.RawMessage `json:"restaurant"`
	DishOfDay       *Dish           `json:"dish_of_day"`
	SignatureDishes []Dish          `json:"signature_dishes"`
	NewDishes       []Dish          `json:"new_dishes"`
}

type Admin struct {
	ID           int64  `db:"id" json:"id"`
	Login        string `db:"login" json:"login"`
	PasswordHash string `db:"password_hash" json:"-"`
	IsActive     bool   `db:"is_active" json:"-"`
}

type Photo struct {
	ID        int64  `json:"id"`
	ObjectKey string `json:"object_key"`
	Position  int    `json:"position"`
	IsPrimary bool   `json:"is_primary,omitempty"`
	Caption   string `json:"caption,omitempty"`
	URL       string `json:"url"`
}
