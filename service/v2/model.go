package v2

import "time"

type ResVersion struct {
	Version               string     `json:"version"`
	VersionName           string     `json:"versionName"`
	URL                   string     `json:"url"`
	Os                    string     `json:"os"`
	Update                string     `json:"update"` // Windows & Linux 端兼容栏位，与 ReleaseDescriptionCHS 等价。
	CreatedAt             time.Time  `json:"createdAt"`
	UpdatedAt             time.Time  `json:"updatedAt"`
	DeletedAt             *time.Time `json:"deletedAt"`
	CreatedAtTs           int64      `json:"createdAtTs"`
	UpdatedAtTs           int64      `json:"updatedAtTs"`
	DeletedAtTs           *int64     `json:"deletedAtTs"`
	ReleaseDescriptionENU string     `json:"releaseDescriptionENU"` // 发行说明（英文）
	ReleaseDescriptionCHS string     `json:"releaseDescriptionCHS"` // 发行说明（中文）
}
