package phrase

// LocaleUserPreview struct for LocaleUserPreview
type LocaleUserPreview struct {
	Id       string `json:"id"`
	Username string `json:"username,omitempty"`
	Name     string `json:"name,omitempty"`
	Role     string `json:"role,omitempty"`
}
