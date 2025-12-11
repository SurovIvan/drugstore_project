package dto

type CreatePharmacyReviewRequest struct {
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
	Comment string `json:"comment"`
}

type PharmacyReviewResponse struct {
	ID         uint   `json:"id"`
	UserID     uint   `json:"user_id"`
	PharmacyID uint   `json:"pharmacy_id"`
	Rating     int    `json:"rating"`
	Comment    string `json:"comment"`
	CreatedAt  string `json:"created_at"`
}
