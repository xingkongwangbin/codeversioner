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

## POST  新增版本

POST 192.168.19.2:18090/addVersion

> Body 请求参数

```json
{
  "version": "250301",
  "url": "https://moral-pendant.name/",
  "os": "android",
  "updata": "update detail",
  "versionName":"android-versionName-01"
}
```

### 请求参数

| 名称        | 位置 | 类型   | 必选 | 中文名   | 说明       |
| ----------- | ---- | ------ | ---- | -------- | ---------- |
| version     | body | string | 是   | 版本日期 | yymmdd格式 |
| url         | body | string | 是   | 地址     | none       |
| os          | body | string | 是   | 系统     | none       |
| updata      | body | string | 是   | 修改说明 | none       |
| versionName | body | string | 是   | 版本名称 | none       |

> 返回示例

```json
{
  "code": 1,
  "msg": "保存成功",
  "data": null
}
```

### 返回结果

| 状态码 | 状态码含义                                              | 说明 | 数据模型 |
| ------ | ------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1) | none | Inline   |

### 返回数据结构

## GET 获取版本信息

GET https://ipify.feishunet.com/getVersion

1. 如果 os 为空，返回所有数据的最新版本

2. 如果 os 不为空，type 为空 返回这个 os 数据的历史版本

3. 如果 os 和 type 不为空 返回这个 os 数据的最新版本的 type 字段

4. 以上三种情况都不符合，返回未知错误

### 请求参数

| 名称 | 位置  | 类型   | 必选 | 中文名 | 说明         |
| ---- | ----- | ------ | ---- | ------ | ------------ |
| os   | query | string | 否   |        | 系统类型     |
| type | query | string | 否   |        | 返回字段类型 |

> 返回示例

```json
{
  "code": 1,
  "msg": "",
  "data": "修改内修复首次启动vpn时的流程错误。 -- 06"
}
```

```json
{
  "code": 1,
  "msg": "",
  "recourds": [
    {
      "ID": 5,
      "CreatedAt": "2025-03-01T23:27:45.6736653+08:00",
      "UpdatedAt": "2025-03-01T23:27:45.6736653+08:00",
      "DeletedAt": null,
      "version": "250301",
      "versionName":"android-versionName-01",
      "url": "android-url-03",
      "os": "android",
      "update": "修改内修复首次启动vpn时的流程错误。 -- 06"
    }
  ],
  "total": 1
}
```

```json
{
  "code": 1,
  "msg": "",
  "recourds": [
    {
      "ID": 3,
      "CreatedAt": "2025-02-15T23:33:44.5620149+08:00",
      "UpdatedAt": "2025-02-15T23:33:44.5620149+08:00",
      "DeletedAt": null,
      "version": "20250212",
       "versionName":"android-versionName-01", 
      "url": "u1111",
      "os": "windows",
      "update": ""
    },
    {
      "ID": 4,
      "CreatedAt": "2025-02-15T23:33:44.5620149+08:00",
      "UpdatedAt": "2025-02-15T23:33:44.5620149+08:00",
      "DeletedAt": null,
      "version": "20250212",
       "versionName":"android-versionName-01", 
      "url": "update content",
      "os": "windows",
      "update": ""
    },
    {
      "ID": 5,
      "CreatedAt": "2025-03-01T23:27:45.6736653+08:00",
      "UpdatedAt": "2025-03-01T23:27:45.6736653+08:00",
      "DeletedAt": null,
      "version": "250301",
      "versionName":"android-versionName-01",
      "url": "android-url-03",
      "os": "android",
      "update": "修改内修复首次启动vpn时的流程错误。 -- 06"
    }
  ],
  "total": 3
}
```

### 返回结果

| 状态码 | 状态码含义                                              | 说明 | 数据模型 |
| ------ | ------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1) | none | Inline   |

### 返回数据结构

## POST 监测版本

POST https://ipify.feishunet.com/checkVersion

status值： 1版本高于服务端;2版本与服务端一致;3版本低于服务端

> Body 请求参数

```json
{
  "os": "android",
  "version": "250300"
}
```

### 请求参数

| 名称    | 位置 | 类型   | 必选 | 中文名   | 说明       |
| ------- | ---- | ------ | ---- | -------- | ---------- |
| os      | body | string | 是   | 系统     | none       |
| version | body | string | 是   | 版本日期 | yymmdd格式 |

> 返回示例

```json
{
  "code": 1,
  "msg": "版本低于服务端;需要更新",
  "data": {
    "status": 3
  }
}
```

```json
{
  "code": 0,
  "msg": "未知错误",
  "data": ""
}
```

### 返回结果

| 状态码 | 状态码含义                                              | 说明 | 数据模型 |
| ------ | ------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称   | 类型    | 必选 | 约束 | 中文名   | 说明                                              |
| ------ | ------- | ---- | ---- | -------- | ------------------------------------------------- |
| code   | integer | true | none | code值   | 1成功;0失败                                       |
| msg    | string  | true | none | 返回说明 | none                                              |
| status | string  | true | none | 版本状态 | 1版本高于服务端;2版本与服务端一致;3版本低于服务端 |
