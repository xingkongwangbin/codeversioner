package service

import (
	"log"
	"versioning/common"
	"versioning/global"
	"versioning/models"

	"github.com/gin-gonic/gin"
)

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

func PostVersion(c *gin.Context) {
	var version models.VersionJson
	if err := c.ShouldBindJSON(&version); err != nil {
		common.RespFail(c.Writer, "数据错误")
		return
	}
	log.Println(version.Update)
	// 非空检查
	if version.Os == "" {
		common.RespFail(c.Writer, "os 为空")
		return
	}
	if version.Version == "" {
		common.RespFail(c.Writer, "version 为空")
		return
	}
	if version.URL == "" {
		common.RespFail(c.Writer, "url 为空")
		return
	}
	var varsionSql models.Version
	varsionSql.VersionJson = version
	// 保存到数据库
	if err := global.DB.Create(&varsionSql).Error; err != nil {
		log.Println("sql err:", err.Error())
		common.RespFail(c.Writer, "存入数据库时发生错误:"+err.Error())
		return
	}
	log.Println(varsionSql)

	// 返回成功
	common.RespOK(c.Writer, "保存成功")
}

// GET 接口
// 1. 如果 os 为空，返回所有数据的最新版本
// 2. 如果 os 不为空，type 为空 返回这个 os 数据的历史版本 --- 只返回1条数据的数组
// 3. 如果 os 和 type 不为空 返回这个 os 数据的最新版本的 type 字段
// 4. 以上三种情况都不符合，返回未知错误
func GetLatestVersion(c *gin.Context) {
	os := c.DefaultQuery("os", "")      // 获取查询参数 `os`
	types := c.DefaultQuery("type", "") // 获取查询参数 `type`
	if os != "" && types != "" {
		version := models.Version{}
		if err := global.DB.Where("os = ?", os).Order("created_at desc").First(&version).Error; err != nil {
			common.RespFail(c.Writer, "查找失败")
			return
		}
		switch types {
		case "version":
			common.Resp(c.Writer, 1, version.Version, "")
		case "url":
			common.Resp(c.Writer, 1, version.URL, "")
		case "update":
			common.Resp(c.Writer, 1, version.Update, "")
		case "versionName":
			common.Resp(c.Writer, 1, version.VersionName, "")
		default:
			common.RespFail(c.Writer, "请输入正确的 type")
			return
		}
		return
	} else if os == "" {
		var versions []models.Version
		if err := global.DB.Raw(`
	  SELECT * FROM versions v1
	  WHERE created_at = (
	    SELECT MAX(created_at) FROM versions v2
	    WHERE v1.os = v2.os
	  )
	  ORDER BY os ASC
	`).Scan(&versions).Error; err != nil {
			common.RespFail(c.Writer, "找不到数据")
			return
		}

		// if err := global.DB.Order("created_at desc").Find(&versions).Error; err != nil {
		// 	common.RespFail(c.Writer, "找不到数据")
		// }
		common.RespList(c.Writer, 1, versions, len(versions))
		return

	} else if os != "" {
		versions := make([]models.Version, 0)
		if err := global.DB.Where("os = ?", os).Order("created_at desc").Find(&versions).Error; err != nil {
			common.RespFail(c.Writer, "找不到数据")
			return
		}
		// 只返回第一条数据
		if len(versions) > 0 {
			versions = versions[:1]
		}
		common.RespList(c.Writer, 1, versions, len(versions))
		return
	}

	//  出现未知错误
	common.RespFail(c.Writer, "未知错误")
}

func GetLatestVersionV2(c *gin.Context) {
	os := c.DefaultQuery("os", "")      // 获取查询参数 `os`
	types := c.DefaultQuery("type", "") // 获取查询参数 `type`

	if os != "" && types != "" {
		handleSpecificTypeRequest(c, os, types)
		return
	}

	if os == "" {
		handleAllLatestVersionsRequest(c)
		return
	}

	handleOsSpecificRequest(c, os)
}

func handleSpecificTypeRequest(c *gin.Context, os, types string) {
	version := models.Version{}
	if err := global.DB.Where("os = ?", os).Order("created_at desc").First(&version).Error; err != nil {
		common.RespFail(c.Writer, "查找失败")
		return
	}

	responseMap := map[string]interface{}{
		"version":     version.Version,
		"url":         version.URL,
		"update":      version.Update,
		"versionName": version.VersionName,
	}

	if value, exists := responseMap[types]; exists {
		common.Resp(c.Writer, 1, value, "")
	} else {
		common.RespFail(c.Writer, "请输入正确的 type")
	}
}

func handleAllLatestVersionsRequest(c *gin.Context) {
	var versions []models.Version
	query := `
		SELECT * FROM versions v1
		WHERE created_at = (
			SELECT MAX(created_at) FROM versions v2
			WHERE v1.os = v2.os
		)
		ORDER BY os ASC
	`
	if err := global.DB.Raw(query).Scan(&versions).Error; err != nil {
		common.RespFail(c.Writer, "找不到数据")
		return
	}

	resVersions := mapVersionsToResponse(versions)
	common.RespListV2(c.Writer, 1, resVersions, len(resVersions))
}

func handleOsSpecificRequest(c *gin.Context, os string) {
	var versions []models.Version
	if err := global.DB.Where("os = ?", os).Order("created_at desc").Find(&versions).Error; err != nil {
		common.RespFail(c.Writer, "找不到数据")
		return
	}

	if len(versions) > 0 {
		versions = versions[:1]
	}

	resVersions := mapVersionsToResponse(versions)
	common.RespListV2(c.Writer, 1, resVersions, len(resVersions))
}

func mapVersionsToResponse(versions []models.Version) []ResVersion {
	resVersions := make([]ResVersion, len(versions))
	for i, v := range versions {
		resVersions[i] = ResVersion{
			Version:     v.Version,
			VersionName: v.VersionName,
			URL:         v.URL,
			Os:          v.Os,
			Update:      v.Update,
		}
	}
	return resVersions
}

// CheckVersion 接口
// 用于检查用户的版本是否为最新版本
func CheckVersion(c *gin.Context) {

	version := models.Version{}
	if err := c.ShouldBindJSON(&version); err != nil {
		common.RespFail(c.Writer, "数据解析失败")
	}

	os := version.Os
	date := version.Version

	if os == "" || date == "" {
		common.RespFail(c.Writer, "os 或 version 为空")
		return
	}

	latestVersion := models.Version{}
	if err := global.DB.Where("os = ?", os).Order("created_at desc").First(&latestVersion).Error; err != nil {
		common.RespFail(c.Writer, "找不到历史数据")
		return
	}

	// 这里返回版本状态 1版本高于服务端;2版本与服务端一致;3版本低于服务端
	if date > latestVersion.Version {
		common.Resp(c.Writer, 1, map[string]int{"status": 1}, "版本高于服务端;不需要更新")
	} else if date == latestVersion.Version {
		common.Resp(c.Writer, 1, map[string]int{"status": 2}, "版本与服务端一致;不需要更新")
	} else {
		common.Resp(c.Writer, 1, map[string]int{"status": 3}, "版本低于服务端;需要更新")
	}

}
