package v2

import "time"

type ResVersion struct {
	Version               string    `json:"version"`
	VersionName           string    `json:"versionName"`
	URL                   string    `json:"url"`
	Os                    string    `json:"os"`
	Update                string    `json:"update"`
	CreatedAtTs           time.Time `json:"createdAtTs"`
	UpdatedAtTs           time.Time `json:"updatedAtTs"`
	DeletedAtTs           time.Time `json:"deletedAtTs"`
	ReleaseDescriptionENU string    `json:"releaseDescriptionENU"`
	ReleaseDescriptionCHS string    `json:"releaseDescriptionCHS"`
}
