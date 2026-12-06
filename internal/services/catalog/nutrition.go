package catalog

import (
	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func validateDishNutrition(n *entity.Nutrition) error {
	if n == nil {
		return nil
	}
	for _, v := range []*float64{n.Calories, n.Protein, n.Fat, n.Carbohydrates} {
		if n.IsManual {
			if v == nil || !entity.IsValidMeasuredValue(*v) {
				return errs.ErrInvalid
			}
		} else if v != nil {
			return errs.ErrInvalid
		}
	}
	return nil
}
