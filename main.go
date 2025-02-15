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
	version := Version{}

	if err := c.ShouldBindJSON(&version); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// os version url 不能为空 进行检查
	if version.Os == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "os 为空"})
		return
	}
	if version.Version == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "version 为空"})
		return
	}
	if version.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url 为空"})
		return
	}

	// 保存到数据库
	if err := db.Create(&version).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
	os := c.DefaultQuery("os", "")      // 获取查询参数 `os`
	types := c.DefaultQuery("type", "") // 获取查询参数 `type`

	if os != "" && types != "" {
		version := Version{}
		if err := db.Where("os = ?", os).Order("created_at desc").First(&version).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "找不到数据"})
			return
		}
		switch types {
		case "version":
			c.JSON(http.StatusOK, gin.H{"data": version.Version})
		case "url":
			c.JSON(http.StatusOK, gin.H{"data": version.URL})
		case "update":
			c.JSON(http.StatusOK, gin.H{"data": version.Update})
		default:
			c.JSON(http.StatusOK, gin.H{"data": "找不到数据"})
			return
		}
		return
	} else if os == "" {
		var versions []Version
		if err := db.Raw(`
			SELECT * FROM versions v1
			WHERE created_at = (
				SELECT MAX(created_at) FROM versions v2
				WHERE v1.os = v2.os
			)
		`).Scan(&versions).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "找不到数据"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": versions})
		return

	} else if os != "" {
		versions := make([]Version, 0)
		if err := db.Where("os = ?", os).Order("created_at desc").Find(&versions).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "找不到数据"})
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
	// Archs   string `json:"archs"`
	Os     string `json:"os"`
	Update string `json:"update"`
}

// 传入格式
// type PostVersion struct {
// 	Os      string  `json:"os"`
// 	Version string  `json:"version"`
// 	Update  string  `json:"update"`
// 	Archs   []Archs `json:"archs"`
// }

// 架构
// type Archs struct {
// 	ArchsName string `json:"archsName"`
// 	Url       string `json:"url"`
// }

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
