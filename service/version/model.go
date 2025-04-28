package service

type ResVersion struct {
	Version     string `json:"version"`
	VersionName string `json:"versionName"`
	URL         string `json:"url"`
	Os          string `json:"os"`
	Update      string `json:"update"`
}
