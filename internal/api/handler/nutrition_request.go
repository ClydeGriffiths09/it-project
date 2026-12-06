package handler

import (
	"bytes"
	"encoding/json"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

type nutritionRequest struct {
	IsManual      *bool    `json:"is_manual"`
	Calories      *float64 `json:"calories"`
	Protein       *float64 `json:"protein"`
	Fat           *float64 `json:"fat"`
	Carbohydrates *float64 `json:"carbohydrates"`
}

func (r *nutritionRequest) UnmarshalJSON(data []byte) error {
	type plain nutritionRequest
	var value plain
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	if value.IsManual == nil {
		return errs.ErrInvalid
	}
	*r = nutritionRequest(value)
	return nil
}

func (r *nutritionRequest) nutrition() *entity.Nutrition {
	if r == nil || r.IsManual == nil {
		return nil
	}
	return &entity.Nutrition{
		IsManual: *r.IsManual, Calories: r.Calories, Protein: r.Protein,
		Fat: r.Fat, Carbohydrates: r.Carbohydrates,
	}
}
