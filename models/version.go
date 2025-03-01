package models

import "github.com/jinzhu/gorm"

// Version 用于存储版本信息
type Version struct {
	gorm.Model
	Version string `json:"version"`
	URL     string `json:"url"`
	Os      string `json:"os"`
	Update  string `json:"update"`
}
