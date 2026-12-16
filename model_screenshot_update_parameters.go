package phrase

import (
	"os"
)

// ScreenshotUpdateParameters struct for ScreenshotUpdateParameters
type ScreenshotUpdateParameters struct {
	// specify the branch to use
	Branch string `json:"branch,omitempty"`
	// Display name of the screenshot. Must be unique within the project (case-insensitive). Must not be empty. Omit to leave unchanged.
	Name string `json:"name,omitempty"`
	// Description of the screenshot. Send an empty string or `null` to clear the value; omit the field to leave it unchanged. The Phrase CLI drops `null` values before sending, so use an empty string there.
	Description *NullableString `json:"description,omitempty"`
	// Ignored. The image file of an existing screenshot cannot be changed; delete the screenshot and create a new one instead.
	Filename *os.File `json:"filename,omitempty"`
}
