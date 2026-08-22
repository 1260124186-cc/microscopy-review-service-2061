# 修复前故障复现（Docker）

## 项目与标准命令
项目是载玻片复核服务，标准构建命令为 `go build ./...`，标准测试命令为 `go test ./...`。

## 环境构建与编译
当前平台 Docker 镜像构建成功，容器内 `go version` 为 `go1.26.2 linux/arm64`，并且 `go build ./...` 成功。

## 故障触发步骤
创建一张可用载玻片，打开一个复核会话，再调用归档接口 `POST /slides/{id}/archive`。同一场景也可通过服务层归档操作触发。

## 实际错误输出
归档请求返回 HTTP 200，并返回状态为 `archived` 的载玻片；复核会话仍然存在。定向回归测试 `TestArchiveEndpointRejectsActiveSession`、`TestArchiveSlideRefusesOpenSession`、`TestRepositoryArchiveIsAtomic` 和 `TestArchivePolicyRejectsOpenSession` 在修复前失败。

## 期望行为
存在进行中会话时，归档应返回冲突错误，载玻片保持可用，已有会话继续保留；没有活动会话时才允许归档。
