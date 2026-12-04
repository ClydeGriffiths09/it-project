package handler

import "project/internal/domain/entity"

func (r dishRequest) dish() entity.Dish {
	dish := entity.Dish{
		CategoryID:    r.CategoryID,
		Name:          r.Name,
		Description:   r.Description,
		PortionWeight: r.PortionWeight,
		Price:         r.Price,
		IsSignature:   r.IsSignature,
		Nutrition:     r.Nutrition,
	}
	if r.Ingredients != nil {
		ingredients := make([]entity.DishIngredient, 0, len(*r.Ingredients))
		for _, ingredient := range *r.Ingredients {
			ingredients = append(ingredients, entity.DishIngredient{ID: ingredient.IngredientID, Weight: ingredient.Weight})
		}
		dish.Ingredients = &ingredients
	}
	return dish
}
