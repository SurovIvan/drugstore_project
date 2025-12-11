package dto

type UserResponse struct {
	ID        uint   `json:"id"`
	Email     string `json:"email"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"`
	RoleID    uint   `json:"role_id"`
	CreatedAt string `json:"created_at"`
}
