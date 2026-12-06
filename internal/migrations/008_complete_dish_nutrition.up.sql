BEGIN;

INSERT INTO dish_nutrition (dish_id, is_manual)
SELECT id, false FROM dishes
ON CONFLICT (dish_id) DO NOTHING;

ALTER TABLE dish_nutrition ADD CONSTRAINT dish_nutrition_finite_check CHECK (
    calories <> 'NaN'::numeric AND protein <> 'NaN'::numeric
    AND fat <> 'NaN'::numeric AND carbohydrates <> 'NaN'::numeric
);

CREATE OR REPLACE VIEW dish_nutrition_view AS
SELECT d.id AS dish_id, dn.is_manual,
    CASE WHEN dn.is_manual THEN dn.calories ELSE COALESCE(ROUND(t.calories, 2), 0::numeric) END AS calories,
    CASE WHEN dn.is_manual THEN dn.protein ELSE COALESCE(ROUND(t.protein, 2), 0::numeric) END AS protein,
    CASE WHEN dn.is_manual THEN dn.fat ELSE COALESCE(ROUND(t.fat, 2), 0::numeric) END AS fat,
    CASE WHEN dn.is_manual THEN dn.carbohydrates ELSE COALESCE(ROUND(t.carbohydrates, 2), 0::numeric) END AS carbohydrates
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

CREATE TRIGGER trg_dish_nutrition_audit
AFTER INSERT OR UPDATE OR DELETE ON dish_nutrition
FOR EACH ROW
EXECUTE FUNCTION fn_audit_log('dish_id');

COMMIT;