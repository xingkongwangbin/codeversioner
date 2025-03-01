# 接口文档

## 基本信息

- **内网post地址**: `192.168.19.2:18090`

- **公网get地址**: `https://ipify.feishunet.com`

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
## 编译容器上传到仓库
```bash
3.104/root/codeversioner
docker build -t 192.168.0.226/feishuwg/fscloud:codeversioner . --no-cache
docker push 192.168.0.226/feishuwg/fscloud:codeversioner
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
# 请求

## get请求

路径：https://ipify.feishunet.com//getVersion

### 1. 请求所有系统最新版本信息

请求示例：https://ipify.feishunet.com//getVersion

返回：

```
{
	"data": [
		{
			"ID": 2,
			"CreatedAt": "2025-02-16T00:25:15.700693853+08:00",
			"UpdatedAt": "2025-02-16T00:25:15.700693853+08:00",
			"DeletedAt": null,
			"version": "202111150214",
			"url": "ur3344444",
			"os": "windows",
			"update": "修改内修复首次启动vpn时的流程错误。"
		},
		{
			"ID": 3,
			"CreatedAt": "2025-02-16T00:25:20.795647345+08:00",
			"UpdatedAt": "2025-02-16T00:25:20.795647345+08:00",
			"DeletedAt": null,
			"version": "202111150214",
			"url": "ur3344444",
			"os": "linux",
			"update": "修改内修复首次启动vpn时的流程错误。"
		}
	]
}
```

### 2. 请求指定系统历史提交版本

请求地址：https://ipify.feishunet.com//getVersion?os=windows

- os：系统名称

返回：

```
{
	"data": [
		{
			"ID": 2,
			"CreatedAt": "2025-02-16T00:25:15.700693853+08:00",
			"UpdatedAt": "2025-02-16T00:25:15.700693853+08:00",
			"DeletedAt": null,
			"version": "202111150214",
			"url": "ur3344444",
			"os": "windows",
			"update": "修改内修复首次启动vpn时的流程错误。"
		},
		{
			"ID": 1,
			"CreatedAt": "2025-02-16T00:25:08.380952151+08:00",
			"UpdatedAt": "2025-02-16T00:25:08.380952151+08:00",
			"DeletedAt": null,
			"version": "20250214",
			"url": "ur334444444444",
			"os": "windows",
			"update": "修改内修复首次启动vpn时的流程错误。"
		}
	]
}
```

### 3. 请求指定系统最新提交版本中单个参数

请求路径：https://ipify.feishunet.com//getVersion?os=windows&type=update

- os:系统名称
- type:参数名

返回：

```
{
	"data": "修改内修复首次启动vpn时的流程错误。"
}
```



## post 请求

请求路径：http://192.168.19.2:18090/addVersion

header: {Content-Type: application/json}

请求示例：

```
{
    "os":"linux",
    "update":"修改内修复首次启动vpn时的流程错误。",
    "version": "202111150214",
    "url":"ur3344444"
}
```

- os：系统名称
- update：修改说明
- version：版本号
- url：下载路径

成功返回：

```
{
	"message": "success"
}
```

错误返回：

```
{
	"error": "未知错误"
}
```

