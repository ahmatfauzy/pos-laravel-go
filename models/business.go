package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Business struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	Currency   string          `json:"currency" db:",default"`
	Timezone   string          `json:"timezone" db:",default"`
	TaxEnabled bool            `json:"tax_enabled" db:",default"`
	TaxRate    numeric.Decimal `json:"tax_rate" db:",default"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}
