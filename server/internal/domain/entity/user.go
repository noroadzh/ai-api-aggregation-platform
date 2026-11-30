package entity

type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
	UserRoleUser  UserRole = "user"
)

type User struct {
	ID           string   `json:"id"`
	Username     string   `json:"username"`
	DisplayName  string   `json:"display_name"`
	Role         UserRole `json:"role"`
	TenantID     string   `json:"tenant_id"`
	BalanceMicro int64    `json:"balance_micro"`
	Currency     string   `json:"currency"`
	Status       string   `json:"status"` // active | disabled
	CreatedAt    string   `json:"created_at"`
}

type AuthConfigView struct {
	AllowRegister bool `json:"allow_register"`
}
