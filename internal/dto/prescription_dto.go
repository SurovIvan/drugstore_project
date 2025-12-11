package dto

type CreatePrescriptionRequest struct {
	ProductID  uint   `json:"product_id" binding:"required"`
	DoctorName string `json:"doctor_name" binding:"required"`
	IssueDate  string `json:"issue_date" binding:"required"`
	ExpiryDate string `json:"expiry_date" binding:"required"`
}

type PrescriptionResponse struct {
	ID         uint   `json:"id"`
	UserID     uint   `json:"user_id"`
	ProductID  uint   `json:"product_id"`
	DoctorName string `json:"doctor_name"`
	IssueDate  string `json:"issue_date"`
	ExpiryDate string `json:"expiry_date"`
	IsUsed     bool   `json:"is_used"`
}
