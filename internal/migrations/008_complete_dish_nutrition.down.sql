BEGIN;

DROP TRIGGER IF EXISTS trg_dish_nutrition_audit ON dish_nutrition;
ALTER TABLE dish_nutrition DROP CONSTRAINT dish_nutrition_finite_check;

CREATE OR REPLACE VIEW dish_nutrition_view AS
SELECT d.id AS dish_id, dn.is_manual,
    CASE WHEN dn.is_manual THEN dn.calories ELSE t.calories END AS calories,
    CASE WHEN dn.is_manual THEN dn.protein ELSE t.protein END AS protein,
    CASE WHEN dn.is_manual THEN dn.fat ELSE t.fat END AS fat,
    CASE WHEN dn.is_manual THEN dn.carbohydrates ELSE t.carbohydrates END AS carbohydrates
FROM dishes d
LEFT JOIN dish_nutrition dn ON dn.dish_id = d.id
LEFT JOIN LATERAL (
    SELECT SUM(di.weight * i.calories / 100) AS calories,
           SUM(di.weight * i.protein / 100) AS protein,
           SUM(di.weight * i.fat / 100) AS fat,
           SUM(di.weight * i.carbohydrates / 100) AS carbohydrates
    FROM dish_ingredients di JOIN ingredients i ON i.id = di.ingredient_id
    WHERE di.dish_id = d.id
) t ON true;

COMMIT;