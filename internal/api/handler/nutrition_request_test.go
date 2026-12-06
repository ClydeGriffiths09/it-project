package handler

import (
	"encoding/json"
	"testing"
)

func TestDishNutritionRequest(t *testing.T) {
	for _, tc := range []struct {
		name, body               string
		invalid, present, manual bool
	}{
		{"omitted", `{"price":10}`, false, false, false},
		{"auto", `{"nutrition":{"is_manual":false}}`, false, true, false},
		{"manual", `{"nutrition":{"is_manual":true,"calories":0,"protein":0,"fat":0,"carbohydrates":0}}`, false, true, true},
		{"null", `{"nutrition":null}`, true, false, false},
		{"empty", `{"nutrition":{}}`, true, false, false},
		{"missing_mode", `{"nutrition":{"calories":10}}`, true, false, false},
		{"null_mode", `{"nutrition":{"is_manual":null}}`, true, false, false},
		{"string_mode", `{"nutrition":{"is_manual":"false"}}`, true, false, false},
		{"unknown_key", `{"nutrition":{"is_manual":false,"calorie":10}}`, true, false, false},
		{"wrong_value_type", `{"nutrition":{"is_manual":true,"calories":"10"}}`, true, false, false},
		{"array", `{"nutrition":[]}`, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r dishRequest
			err := json.Unmarshal([]byte(tc.body), &r)
			if (err != nil) != tc.invalid {
				t.Fatalf("unexpected error: %v", err)
			}
			if err != nil {
				return
			}
			n := r.dish().Nutrition
			if (n != nil) != tc.present || n != nil && n.IsManual != tc.manual {
				t.Fatalf("unexpected nutrition: %+v", n)
			}
			if tc.manual && (n.Calories == nil || *n.Calories != 0 || n.Protein == nil || n.Fat == nil || n.Carbohydrates == nil) {
				t.Fatal("explicit zero was lost")
			}
		})
	}
}
