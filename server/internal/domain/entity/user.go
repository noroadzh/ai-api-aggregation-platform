package entity

type UserRole string

const (
	UserRoleAdmin    UserRole = "admin"
	UserRoleOperator UserRole = "operator"
	UserRoleReadonly UserRole = "readonly"
	UserRoleUser     UserRole = "user"
)

type User struct {
	ID            string   `json:"id"`
	Username      string   `json:"username"`
	DisplayName   string   `json:"display_name"`
	Email         string   `json:"email,omitempty"`
	EmailVerified bool     `json:"email_verified"`
	Role          UserRole `json:"role"`
	TenantID      string   `json:"tenant_id"`
	ProjectID     string   `json:"project_id,omitempty"` // F-04 sub-account bound to project
	DepartmentID  string   `json:"department_id,omitempty"`
	BalanceMicro  int64    `json:"balance_micro"`
	Currency      string   `json:"currency"`
	Status        string   `json:"status"` // active | disabled | pending
	CreatedAt     string   `json:"created_at"`
}

type AuthConfigView struct {
	AllowRegister      bool   `json:"allow_register"`
	RequireEmailVerify bool   `json:"require_email_verify"`
	OIDCEnabled        bool   `json:"oidc_enabled"`
	OIDCLoginURL       string `json:"oidc_login_url,omitempty"`
}
