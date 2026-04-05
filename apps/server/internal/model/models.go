package model

import "time"

type Organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Project struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Environment struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Secret struct {
	ID            string    `json:"id"`
	EnvironmentID string    `json:"environment_id"`
	Key           string    `json:"key"`
	Value         string    `json:"value"`
	Version       int       `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type SecretRow struct {
	ID             string    `json:"id"`
	EnvironmentID  string    `json:"environment_id"`
	Key            string    `json:"key"`
	EncryptedValue []byte    `json:"-"`
	Version        int       `json:"version"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Role struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Membership struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	ProjectID string    `json:"project_id"`
	RoleID    string    `json:"role_id"`
	RoleName  string    `json:"role_name"`
	CreatedAt time.Time `json:"created_at"`
}

type EnvironmentAccess struct {
	ID            string `json:"id"`
	MembershipID  string `json:"membership_id"`
	EnvironmentID string `json:"environment_id"`
	CanWrite      bool   `json:"can_write"`
}

type ServiceToken struct {
	ID            string     `json:"id"`
	EnvironmentID string     `json:"environment_id"`
	TokenHash     string     `json:"-"`
	Label         string     `json:"label"`
	ExpiresAt     *time.Time `json:"expires_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

type OIDCPolicy struct {
	ID             string    `json:"id"`
	EnvironmentID  string    `json:"environment_id"`
	Issuer         string    `json:"issuer"`
	SubjectPattern string    `json:"subject_pattern"`
	CreatedAt      time.Time `json:"created_at"`
}

type AuditEntry struct {
	ID             string    `json:"id"`
	UserID         *string   `json:"user_id"`
	ServiceTokenID *string   `json:"service_token_id"`
	Action         string    `json:"action"`
	ResourceType   *string   `json:"resource_type"`
	ResourceID     *string   `json:"resource_id"`
	Metadata       any       `json:"metadata"`
	IPAddress      string    `json:"ip_address"`
	CreatedAt      time.Time `json:"created_at"`
}

type Identity struct {
	Type           string
	UserID         *string
	ServiceTokenID *string
	EnvironmentID  *string
}
