package models

import "github.com/jinzhu/gorm"

// Version 用于存储版本信息
type Version struct {
	gorm.Model
	VersionJson
}

type VersionJson struct {
	Version               string `json:"version"`
	VersionName           string `json:"versionName"`
	URL                   string `json:"url"`
	Os                    string `json:"os"`
	Update                string `json:"update"`
	ReleaseDescriptionENU string `json:"releaseDescriptionENU"`
	ReleaseDescriptionCHS string `json:"releaseDescriptionCHS"`
}
