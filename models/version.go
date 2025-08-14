package models

import "github.com/jinzhu/gorm"

// Version 用于存储版本信息
type Version struct {
	gorm.Model
	VersionJson
}

// VersionJson 定义了版本信息的JSON结构，用于API交互和数据存储
type VersionJson struct {
	// Version 表示版本号，通常使用日期格式如"20250212"，用于版本比较和识别
	Version string `json:"version"`
	// VersionName 表示版本的名称或标识，如"1.0.0"或"Beta 2.3"等
	VersionName string `json:"versionName"`
	// URL 表示此版本软件包的下载链接
	URL string `json:"url"`
	// Os 表示此版本适用的操作系统，如"windows"、"macos"、"linux"等
	Os string `json:"os"`
	// Update 表示此版本的更新内容摘要，通常是中文描述
	Update string `json:"update"`
	// ReleaseDescriptionENU 表示英文(English)版本的发布说明
	ReleaseDescriptionENU string `json:"releaseDescriptionENU"`
	// ReleaseDescriptionCHS 表示简体中文(Chinese Simplified)版本的发布说明
	ReleaseDescriptionCHS string `json:"releaseDescriptionCHS"`
}
