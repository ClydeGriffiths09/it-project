BEGIN;

ALTER TABLE dish_views DROP CONSTRAINT dish_views_dish_id_fkey;

COMMIT;
