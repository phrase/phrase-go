package phrase

// LocalePreviewGlobal struct for LocalePreviewGlobal
type LocalePreviewGlobal struct {
	// The ID of the locale. Global Job Templates will return `null` here.
	Id   *NullableString `json:"id,omitempty"`
	Name string          `json:"name,omitempty"`
	Code string          `json:"code,omitempty"`
}
