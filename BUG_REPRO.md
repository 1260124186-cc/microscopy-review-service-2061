# Bug reproduction

## 项目与标准命令
- 项目：microscopy-review-service
- 标准验证命令：the targeted commands in `verify_cmds.txt`
- 验证方式：在 Docker `golang:1.26.2` 容器中执行。

## 环境构建与编译
使用当前平台 Docker 构建 bug 环境，`go build ./...` 成功；随后把复现测试作为独立验证资产加入临时容器上下文，不进入模型工作区。

## 故障触发步骤
1. 登记一张可用载玻片。
2. 将载玻片归档。
3. 尝试围绕该载玻片创建新的复核会话。
4. 检查模型、策略和服务层对资源状态的判断。

## 实际错误输出
```text
--- FAIL: TestArchivedSlideIsNotReviewable (0.00s)
    slide_lifecycle_test.go:11: archived slide accepted
FAIL
FAIL    example.com/microscopy-review-service/internal/model  0.003s
--- FAIL: TestArchivedSlideRejectedByPolicy (0.00s)
    slide_policy_test.go:12: policy allowed archived slide
FAIL
FAIL    example.com/microscopy-review-service/internal/policy  0.002s
--- FAIL: TestOpenSessionRefusesArchivedSlide (0.00s)
    archived_session_test.go:20: got <nil>
FAIL
FAIL    example.com/microscopy-review-service/internal/service  0.002s
```

## 期望行为
归档载玻片不能创建新的复核会话，服务应返回稳定的冲突语义且不写入会话；可用载玻片仍应能够正常创建复核会话。
