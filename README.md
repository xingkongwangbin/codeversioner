# 接口文档

## 基本信息

- **地址**: `192.168.3.104:8090`

---

## 接口 1: `/addVersion`

### 请求方式
- **POST**

### 入参
```json
{
  "version": "1.2.0",
  "url": "http://example.com/download/1.2.0",
  "name": "MyAp1p2",
  "system": "windows",
  "updata": "111"
}
```

| 参数    | 类型   | 描述     |
| ------- | ------ | -------- |
| version | string | 版本号   |
| url     | string | 下载链接 |
| name    | string | 应用名称 |
| system  | string | 操作系统 |
| updata  | string | 更新编号 |

### 返回值

```
json复制编辑{
	"data": {
		"ID": 1,
		"CreatedAt": "2025-02-07T23:03:11.28420691+08:00",
		"UpdatedAt": "2025-02-07T23:03:11.28420691+08:00",
		"DeletedAt": null,
		"version": "1.2.0",
		"url": "http://example.com/download/1.2.0",
		"name": "MyAp1p2",
		"system": "windows",
		"updata": "111"
	},
	"message": "Version created"
}
```

| 参数    | 类型   | 描述           |
| ------- | ------ | -------------- |
| data    | object | 返回的版本信息 |
| message | string | 返回的操作消息 |

### data 字段说明

| 参数      | 类型    | 描述                      |
| --------- | ------- | ------------------------- |
| ID        | integer | 版本记录的唯一标识        |
| CreatedAt | string  | 创建时间                  |
| UpdatedAt | string  | 更新时间                  |
| DeletedAt | string  | 删除时间 (为空表示未删除) |
| version   | string  | 版本号                    |
| url       | string  | 下载链接                  |
| name      | string  | 应用名称                  |
| system    | string  | 操作系统                  |
| updata    | string  | 更新编号                  |



## 接口 2: `/getVersion?system=windows`

### 请求方式

- **GET**

### 请求参数

| 参数   | 类型   | 描述     |
| ------ | ------ | -------- |
| system | string | 操作系统 |

### 返回值

```
json复制编辑{
	"data": [
		{
			"ID": 1,
			"CreatedAt": "2025-02-07T23:03:11.28420691+08:00",
			"UpdatedAt": "2025-02-07T23:03:11.28420691+08:00",
			"DeletedAt": null,
			"version": "1.2.0",
			"url": "http://example.com/download/1.2.0",
			"name": "MyAp1p2",
			"system": "windows",
			"updata": "111"
		}
	]
}
```

### data 字段说明

- 返回的是符合请求条件的版本列表，每个版本包含与接口 1 相同的字段。

# 创建容器
```yaml
version: '3.8'
services:
  codeversioner:
    image: 192.168.0.226/feishuwg/fscloud:codeversioner
    container_name: codeversioner
    ports:
      - "18090:8090"
    restart: always
```
## caddy代理
```conf
ipify.feishunet.com {
        handle /getVersion* {
                reverse_proxy 192.168.19.2:18090
        }
        handle_path /* {
                reverse_proxy 192.168.19.2:3001 {
                }
        }
}
```
## 生产请求地址
```conf
#get
curl https://ipify.feishunet.com//getVersion?os=windows&archs=386&type=update
#pose
curl -X POST http://192.168.19.2:18090/addVersion \
     -H "Content-Type: application/json" \
     -d '{
      "os":"windows",
      "update":"修改内修复首次启动vpn时的流程错误。",
      "version": "20250212",
      "archs":[
          {
              "archsName":"386",
              "url":"u1111"
          },
          {
              "archsName":"amd64",
              "url":"update content"
          }
      ]
    }
'
```