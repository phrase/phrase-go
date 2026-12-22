package phrase

// JobPreview struct for JobPreview
type JobPreview struct {
	Id    string `json:"id"`
	Name  string `json:"name,omitempty"`
	State string `json:"state,omitempty"`
}
