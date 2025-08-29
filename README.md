# 图片API服务

这是一个简单的Go语言后台服务，提供图片数据的API接口。

## 功能

- GET /api/images - 获取所有图片
- GET /api/images/{id} - 获取指定ID的图片
- POST /api/images - 创建新图片

## 本地运行

1. 确保已安装Go (1.16+)
2. 克隆仓库
3. 安装依赖：
   ```
   go mod download
   ```
4. 运行服务：
   ```
   go run main.go
   ```
5. 服务将在 http://localhost:8080 上运行

## 部署到Railway

1. 在Railway上创建新项目
2. 连接到GitHub仓库
3. Railway会自动检测配置并部署

## 环境变量

- `PORT` - 服务端口（默认：8080）
- `DATABASE_URL` - 数据库连接URL（默认：SQLite）
- `ALLOWED_ORIGINS` - CORS允许的源（默认：*）
- `DEBUG` - 调试模式（默认：false）

## API示例

### 获取所有图片

```
GET /api/images
```

响应：
```json
[
  {
    "id": 1,
    "name": "sample.jpg",
    "url": "https://example.com/images/sample.jpg",
    "size": 1024000,
    "format": "jpg",
    "created_at": "2023-08-29T12:00:00Z",
    "updated_at": "2023-08-29T12:00:00Z"
  }
]
```

### 创建新图片

```
POST /api/images
```

请求体：
```json
{
  "name": "new-image.png",
  "url": "https://example.com/images/new-image.png",
  "size": 2048000,
  "format": "png"
}
```

响应：
```json
{
  "id": 2,
  "name": "new-image.png",
  "url": "https://example.com/images/new-image.png",
  "size": 2048000,
  "format": "png",
  "created_at": "2023-08-29T12:30:00Z",
  "updated_at": "2023-08-29T12:30:00Z"
}
```