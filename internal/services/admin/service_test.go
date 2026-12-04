package admin

import (
	"project/internal/domain/entity"
	"testing"
)

func TestValidateCategory(t *testing.T) {
	blank := "  "
	name := " Soup "
	negative := -1
	zero := 0
	for _, tc := range []struct {
		name          string
		input         entity.CategoryInput
		create, valid bool
	}{
		{"missing", entity.CategoryInput{}, true, false}, {"blank", entity.CategoryInput{Name: &blank}, true, false}, {"negative", entity.CategoryInput{Name: &name, Position: &negative}, true, false}, {"create", entity.CategoryInput{Name: &name}, true, true}, {"position only", entity.CategoryInput{Position: &zero}, false, true}, {"empty patch", entity.CategoryInput{}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if (validateCategory(&tc.input, tc.create) == nil) != tc.valid {
				t.Fatal("unexpected validation result")
			}
		})
	}
}
