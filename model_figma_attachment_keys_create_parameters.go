package phrase

// FigmaAttachmentKeysCreateParameters struct for FigmaAttachmentKeysCreateParameters
type FigmaAttachmentKeysCreateParameters struct {
	// ID of the key to attach the Figma attachment to.
	Id string `json:"id"`
	// specify the branch to use
	Branch string `json:"branch,omitempty"`
}
