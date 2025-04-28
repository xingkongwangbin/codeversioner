package main

import (
	"fmt"

	"versioning/global"
	"versioning/models"
	service "versioning/service/version"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 初始化数据库
	initDB()

	// 初始化 Web 服务
	initWeb()
}

// ------------------ 路由 -------------------

func initWeb() {
	// 设置 Gin 路由
	r := gin.Default()
	{

		r.POST("/addVersion", service.PostVersion)

		r.GET("/getVersion", service.GetLatestVersion)

		r.POST("/checkVersion", service.CheckVersion)

	}
	// v2 接口组
	v2 := r.Group("/v2")
	{
		v2.POST("/addVersion", service.PostVersion)

		v2.GET("/getVersion", service.GetLatestVersionV2)

		v2.POST("/checkVersion", service.CheckVersion)
	}

	// 启动服务
	r.Run(":8090")
}

// ------------------ 数据库 -------------------

func initDB() {
	err := error(nil)
	global.DB, err = gorm.Open(sqlite.Open("./version.db")) // sqlite.Open() 会自动创建文件
	if err != nil {
		panic("连接数据库失败, error: " + err.Error())
	}

	// 自动迁移表结构
	global.DB.AutoMigrate(&models.Version{})
	fmt.Println("数据库初始化成功")
}
