package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 初始化数据库
	db, err := initDatabase()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
		return
	}

	// 设置 Gin 路由
	r := gin.Default()

	r.POST("/addVersion", func(c *gin.Context) {
		postVersion(c, db)
	})

	r.GET("/getVersion", func(c *gin.Context) {
		getLatestVersion(c, db) // 修改后的 GET 请求接口，带 name 参数
	})

	// 启动服务
	r.Run(":8090")
}

// ------------------ 接口 -------------------

// POST 接口，接收版本参数并存储

// 接口传入格式
// {
//     "os":"windows",
//     "update":"修改内容：查看 组网管理时，可以显示延迟和状态。添加 加载数据时的loading。修复首次启动vpn时的流程错误。",
//     "version": "20250212",
//     "archs":[
//         {
//             "archsName":"386",
//             "url":"update content"
//         },
//         {
//             "archsName":"amd64",
//             "url":"update content"
//         }
//     ]
// }

func postVersion(c *gin.Context, db *gorm.DB) {
	var postVersion PostVersion

	if err := c.ShouldBindJSON(&postVersion); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// os version archs archsName url 不能为空 进行检查
	if postVersion.Os == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "os 为空"})
		return
	}
	if postVersion.Version == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "version 为空"})
		return
	}
	if postVersion.Archs == nil || len(postVersion.Archs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "archs 为空"})
		return
	}

	// 将传入的数据转换为 version 结构体数组 全部存入数据库
	versions := make([]Version, 0)
	for _, arch := range postVersion.Archs {
		version := Version{
			Version: postVersion.Version,
			URL:     arch.Url,
			Archs:   arch.ArchsName,
			Os:      postVersion.Os,
			Updata:  postVersion.Update,
		}
		versions = append(versions, version)
	}
	if err := db.Create(&versions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回成功
	c.JSON(http.StatusCreated, gin.H{"message": "success"})

}

// GET 接口
// 1. 如果 os 为空，返回所有数据的最新版本
// 2. 如果 os 和 archs 都不为空，返回指定数据的最新版本
// 3. 如果 os、archs、types 都不为空 返回指定数据的最新版本type字段
// 4. 以上三种情况都不符合，返回未知错误
func getLatestVersion(c *gin.Context, db *gorm.DB) {
	os := c.DefaultQuery("os", "")       // 获取查询参数 `os`
	archs := c.DefaultQuery("archs", "") // 获取查询参数 `archs`
	types := c.DefaultQuery("type", "")  // 获取查询参数 `type`

	if os != "" && archs != "" && types != "" {
		version := Version{}
		if err := db.Where("os = ? AND archs = ?", os, archs).Order("created_at desc").First(&version).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "找不到数据"})
			return
		}
		switch types {
		case "version":
			c.JSON(http.StatusOK, gin.H{"data": version.Version})
		case "url":
			c.JSON(http.StatusOK, gin.H{"data": version.URL})
		case "update":
			c.JSON(http.StatusOK, gin.H{"data": version.Updata})
		default:
			c.JSON(http.StatusOK, gin.H{"data": "找不到数据"})
			return
		}
		return
	} else if os != "" && archs != "" {
		version := Version{}
		if err := db.Where("os = ? AND archs = ?", os, archs).Order("created_at desc").First(&version).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "找不到数据"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": version})
		return
	} else if os == "" {
		var versions []Version
		if err := db.Raw(`
			SELECT * FROM versions v1
			WHERE created_at = (
				SELECT MAX(created_at) FROM versions v2
				WHERE v1.os = v2.os AND v1.archs = v2.archs
			)
		`).Scan(&versions).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "找不到数据"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": versions})
		return

	}

	//  出现未知错误
	c.JSON(http.StatusNotFound, gin.H{"error": "未知错误"})

}

// ------------------ 使用的枚举类 -------------------

// Version 用于存储版本信息
type Version struct {
	gorm.Model
	Version string `json:"version"`
	URL     string `json:"url"`
	Archs   string `json:"archs"`
	Os      string `json:"os"`
	Updata  string `json:"updata"`
}

// 传入格式
type PostVersion struct {
	Os      string  `json:"os"`
	Version string  `json:"version"`
	Update  string  `json:"update"`
	Archs   []Archs `json:"archs"`
}

// 架构
type Archs struct {
	ArchsName string `json:"archsName"`
	Url       string `json:"url"`
}

// ------------------ 数据库 -------------------

func initDatabase() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("./version.db")) // sqlite.Open() 会自动创建文件
	if err != nil {
		return nil, err
	}

	// 自动迁移表结构
	db.AutoMigrate(&Version{})

	return db, nil
}
