package validators

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// CurrencyCode validates that a string is a valid ISO 4217 currency code.
func CurrencyCode() validator.String {
	return currencyCodeValidator{}
}

type currencyCodeValidator struct{}

var _ validator.String = currencyCodeValidator{}

// Valid ISO 4217 currency codes as of 2024
var validCurrencyCodes = map[string]bool{
	// North America
	"USD": true,
	"CAD": true,
	"MXN": true,

	// South America
	"ARS": true,
	"BRL": true,
	"CLP": true,
	"COP": true,
	"PEN": true,
	"UYU": true,

	// Europe
	"EUR": true,
	"GBP": true,
	"CHF": true,
	"SEK": true,
	"NOK": true,
	"DKK": true,
	"ISK": true,
	"CZK": true,
	"HUF": true,
	"PLN": true,
	"RON": true,
	"BGN": true,
	"HRK": true,
	"RUB": true,

	// Asia Pacific
	"JPY": true,
	"CNY": true,
	"INR": true,
	"IDR": true,
	"MYR": true,
	"PHP": true,
	"SGD": true,
	"THB": true,
	"VND": true,
	"AUD": true,
	"NZD": true,
	"KRW": true,

	// Middle East
	"AED": true,
	"SAR": true,
	"AED": true,
	"QAR": true,

	// Africa
	"ZAR": true,
	"EGP": true,
	"NGN": true,
	"KES": true,
}

func (v currencyCodeValidator) Description(ctx context.Context) string {
	return "value must be a valid ISO 4217 currency code"
}

func (v currencyCodeValidator) MarkdownDescription(ctx context.Context) string {
	return "value must be a valid ISO 4217 currency code"
}

func (v currencyCodeValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()

	if !validCurrencyCodes[value] {
		resp.Diagnostics.Append(validatorDiagnostic(
			req.Path,
			"Invalid currency code",
			value,
		))
	}
}
