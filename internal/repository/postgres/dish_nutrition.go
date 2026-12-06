package postgres

import (
	"context"

	"github.com/jmoiron/sqlx"

	"project/internal/domain/entity"
)

func saveDishNutrition(ctx context.Context, tx *sqlx.Tx, id int64, n *entity.Nutrition) error {
	if n.IsManual {
		_, err := tx.ExecContext(ctx, `
            INSERT INTO dish_nutrition (dish_id, is_manual, calories, protein, fat, carbohydrates)
            VALUES ($1, true, $2, $3, $4, $5)
            ON CONFLICT (dish_id) DO UPDATE SET
                is_manual = true,
                calories = EXCLUDED.calories,
                protein = EXCLUDED.protein,
                fat = EXCLUDED.fat,
                carbohydrates = EXCLUDED.carbohydrates
        `, id, n.Calories, n.Protein, n.Fat, n.Carbohydrates)
		return err
	}
	_, err := tx.ExecContext(ctx, `
        INSERT INTO dish_nutrition (dish_id, is_manual)
        VALUES ($1, false)
        ON CONFLICT (dish_id) DO UPDATE SET is_manual = false
    `, id)
	return err
}
