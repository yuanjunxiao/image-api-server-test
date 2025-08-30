# Go API Server

简单的数据存储服务，支持 GET/POST 接口，可部署到 Railway。

## 接口文档

### 获取数据
- **方法**: GET
- **路径**: `/data`
- **响应**:
  ```json
  {"value": "当前存储的数据"}
  ```

### 更新数据
- **方法**: POST
- **路径**: `/data`
- **请求体**:
  ```json
  {"value": "新数据"}
  ```
- **响应**:
  ```json
  {"status": "ok"}
  ```

## 本地开发

1. 启动服务：
   ```bash
   go run main.go
   ```
2. 测试接口：
   ```bash
   # 获取数据
   curl http://localhost:8080/data
   
   # 更新数据
   curl -X POST -H "Content-Type: application/json" -d '{"value":"new-data"}' http://localhost:8080/data
   ```

## 部署到 Railway

1. 安装 [Railway CLI](https://railway.app/docs/cli)
2. 登录并部署：
   ```bash
   railway login
   railway up
   ```
3. 获取部署后的公网访问地址。

## 测试

已通过以下测试：
- [x] 本地 GET/POST 请求
- [x] Railway 生产环境部署