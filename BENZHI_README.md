# BENZHI_README

## 项目说明

- 项目：11DingKing/go-ecfc00-t017-01
- 项目用途：华隆保护站巡护调度后端服务。按管护片区、瞭望塔、防火物资库、生态护林员四类资源自动生成次日巡护候选排班，调度员确认后下发至巡护队；覆盖双人成组巡护、瞭望塔火情/越界十分钟上报 SLA、物资库存安全线自动申领、片区断网本地缓存与按时间戳重传去重、以及多队抢占车辆/物资时按紧急等级优先锁定与候补短信通知等核心业务。
- Go 工具链：`golang:1.26`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-86-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-86-arm64 linux/arm64
docker run -it benzhi-task-86-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-86-arm64:latest
```

## 题目验证命令

1. 预期退出码 0：`go test ./internal/conflict -run "^TestReleasedVehicleGoesToMostUrgentWaiter$" -count=1 -v`
2. 预期退出码 0：`go test -buildvcs=false -count=1 ./...`
3. 预期退出码 0：`GOTOOLCHAIN=local go build -buildvcs=false ./... && GOTOOLCHAIN=local go vet ./...`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
