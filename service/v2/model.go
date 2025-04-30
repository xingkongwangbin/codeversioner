package v2

type ResVersion struct {
	Version               string `json:"version"`
	VersionName           string `json:"versionName"`
	URL                   string `json:"url"`
	Os                    string `json:"os"`
	Update                string `json:"update"`
	CreatedAt             string `json:"createdAt"`
	UpdatedAt             string `json:"updatedAt"`
	DeletedAt             string `json:"deletedAt"`
	ReleaseDescriptionENU string `json:"releaseDescriptionENU"`
	ReleaseDescriptionCHS string `json:"releaseDescriptionCHS"`
}
