package validators

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// Percentage validates that a numeric value is a valid percentage.
func Percentage(minValue, maxValue float64) validator.Float64 {
	return percentageValidator{
		minValue: minValue,
		maxValue: maxValue,
	}
}

// PercentageDefault validates that a numeric value is a valid percentage (0-100 by default).
func PercentageDefault() validator.Float64 {
	return percentageValidator{
		minValue: 0,
		maxValue: 100,
	}
}

type percentageValidator struct {
	minValue float64
	maxValue float64
}

var _ validator.Float64 = percentageValidator{}

func (v percentageValidator) Description(ctx context.Context) string {
	return fmt.Sprintf("value must be a percentage between %.2f and %.2f", v.minValue, v.maxValue)
}

func (v percentageValidator) MarkdownDescription(ctx context.Context) string {
	return fmt.Sprintf("value must be a percentage between `%.2f` and `%.2f`", v.minValue, v.maxValue)
}

func (v percentageValidator) ValidateFloat64(ctx context.Context, req validator.Float64Request, resp *validator.Float64Response) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueFloat64()

	// Check if value is within the specified range
	if value < v.minValue || value > v.maxValue {
		resp.Diagnostics.Append(validatorDiagnostic(
			req.Path,
			fmt.Sprintf("Percentage out of range"),
			fmt.Sprintf("%.2f", value),
		))
	}
}
