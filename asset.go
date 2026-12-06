package main

type AssetType = string

const (
	// a sound played when a break ends
	AssetTypeAudio AssetType = "audio"

	// the html shown by the break overlay
	AssetTypeLayout AssetType = "layout"
)

// json tags are what the binding generator uses for the frontend field names
type Asset struct {
	// what the user sees in the dropdowns
	DisplayName string `json:"displayName"`
	// the file name with its extension, what a breakpoint stores and the player opens
	FileName string    `json:"fileName"`
	Type     AssetType `json:"type"`
}
