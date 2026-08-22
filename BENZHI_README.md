# microscopy-review-service__010 Docker 交付说明

## 项目概览
- 这是一个面向科研团队的本地 Go HTTP 服务。样本管理员登记显微载玻片，复核员创建复核会话并逐帧记录图像元数据，研究负责人在检查完成后归档会话并获得摘要。服务使用内存存储，启动后不需要外部数据库或网络依赖。
- Go module: `example.com/microscopy-review-service`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh microscopy-review-service__010-benzhi linux/amd64
docker run --rm -it microscopy-review-service__010-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `16`, `8080`
