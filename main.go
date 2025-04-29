package main

import (
	"fmt"

	"versioning/global"
	"versioning/models"
	v1 "versioning/service/v1"
	v2 "versioning/service/v2"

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

		r.POST("/addVersion", v1.PostVersion)

		r.GET("/getVersion", v1.GetLatestVersion)

		r.POST("/checkVersion", v1.CheckVersion)

	}
	// v2 接口组
	group02 := r.Group("/v2")
	{
		group02.POST("/addVersion", v2.PostVersion)

		group02.GET("/getVersion", v2.GetLatestVersion)

		group02.POST("/checkVersion", v2.CheckVersion)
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
