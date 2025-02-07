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
func postVersion(c *gin.Context, db *gorm.DB) {
	var version Version

	if err := c.ShouldBindJSON(&version); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查 name、system 是否为空
	if version.Name == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "system 为空"})
		return
	}
	if version.System == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "system 为空"})
		return
	}

	// 检查是否已经存在同名的版本
	var existingVersion Version

	if err := db.Where("name = ?", version.Name).First(&existingVersion).Error; err == nil {
		// 如果已存在，更新现有数据
		existingVersion.Version = version.Version
		existingVersion.URL = version.URL
		existingVersion.System = version.System
		existingVersion.Updata = version.Updata
		db.Save(&existingVersion)
		c.JSON(http.StatusOK, gin.H{"message": "Version updated", "data": existingVersion})
		return
	}

	// 如果不存在，创建新记录
	if err := db.Create(&version).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Version created", "data": version})
}

// GET 接口，获取最新版本
func getLatestVersion(c *gin.Context, db *gorm.DB) {
	system := c.DefaultQuery("system", "") // 获取查询参数 `system`

	if system == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "System parameter is required"})
		return
	}

	var versions []Version
	// 根据 `system` 查询所有版本，按照创建时间排序
	if err := db.Where("system = ?", system).Order("created_at desc").Find(&versions).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No versions found for the given system"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": versions})
}

// ------------------ 使用的枚举类 -------------------

// Version 用于存储版本信息
type Version struct {
	gorm.Model
	Version string `json:"version"`
	URL     string `json:"url"`
	Name    string `json:"name"`
	System  string `json:"system"`
	Updata  string `json:"updata"`
}

// ------------------ 数据库 -------------------

func initDatabase() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("./version.db")) // sqlite.Open() 会自动创建文件
	if err != nil {
		return nil, err
	}

	// 自动迁移表结构
	db.AutoMigrate(&Version{})

	// 设置 Name 为唯一
	db.Exec("CREATE UNIQUE INDEX idx_name ON versions(name)")

	// 设置 Name 字段为 NOT NULL
	db.Exec("ALTER TABLE versions ALTER COLUMN name SET NOT NULL")

	return db, nil
}
