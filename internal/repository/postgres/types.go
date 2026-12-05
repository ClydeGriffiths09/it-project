package postgres

import "github.com/jmoiron/sqlx"

type AdminRepository struct{ db *sqlx.DB }

type DishRepository struct{ db *sqlx.DB }

type MenuRepository struct{ db *sqlx.DB }
