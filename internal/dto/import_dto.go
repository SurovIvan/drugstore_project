package dto

type ProductCSVRow struct {
	Name                 string `csv:"name"`
	Inn                  string `csv:"inn"`
	Manufacturer         string `csv:"manufacturer"`
	CategoryName         string `csv:"category_name"`
	Form                 string `csv:"form"`
	Dosage               string `csv:"dosage"`
	PrescriptionRequired bool   `csv:"prescription_required"`
}

type ImportResponse struct {
	TotalProcessed int      `json:"total_processed"`
	SuccessCount   int      `json:"success_count"`
	FailedCount    int      `json:"failed_count"`
	Errors         []string `json:"errors,omitempty"`
}
