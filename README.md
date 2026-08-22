# 显微样本复核服务

这是一个面向科研团队的本地 Go HTTP 服务。样本管理员登记显微载玻片，复核员创建复核会话并逐帧记录图像元数据，研究负责人在检查完成后归档会话并获得摘要。服务使用内存存储，启动后不需要外部数据库或网络依赖。

## 目录结构

- `cmd/server`：HTTP 服务入口和运行参数。
- `internal/model`：载玻片、会话、图像帧和观察发现模型。
- `internal/store`：线程安全的内存仓储。
- `internal/service`：业务规则、状态转换和摘要生成。
- `internal/httpapi`：路由、请求解码和 JSON 响应。
- `internal/codec`：请求体、分页和统一编码辅助逻辑。
- `internal/audit`、`internal/metrics`：事件记录和运行指标。

## 运行与测试

```bash
go build ./...
go test ./...
go run ./cmd/server --addr 127.0.0.1:8080
```

## HTTP 入口

- `GET /healthz` 返回 `{"status":"ok"}`。
- `POST /slides` 登记载玻片，字段包括 `id`、`label`、`instrument`、`captured_at`。
- `POST /sessions` 创建复核会话，字段包括 `id`、`slide_id`、`reviewer`。
- `POST /sessions/{id}/frames` 追加图像帧，字段包括 `frame_id`、`source`、`quality`。
- `POST /sessions/{id}/findings` 记录观察发现，字段包括 `id`、`category`、`note`。
- `POST /sessions/{id}/finalize` 完成复核会话。
- `GET /slides/{id}` 和 `GET /sessions/{id}` 读取当前状态。
- `POST /slides/{id}/archive` 在没有 open 复核会话时归档载玻片。

## 配置

服务默认监听 `127.0.0.1:8080`，可以通过 `--addr` 修改监听地址。日志输出到标准输出，数据只保存在进程内存中。
