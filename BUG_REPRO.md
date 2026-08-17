# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

抢巡检车的时候紧急任务被普通任务插队了，请帮我修复。

站里只有一辆巡检车可用。先有一支班组（普通紧急度）占着这辆车；随后一张普通紧急度的任务排进候补，接着一张最高紧急等级（critical）的任务也排进候补，两张都收到了候补短信。等占车的那支班组释放车辆之后，车被判给了普通紧急度那张任务，critical 那张继续在候补里干等；只有等普通那张跑完再释放一次，critical 才拿到车。

期望：资源释放时必须先交给候补里紧急等级最高的任务，紧急等级相同时按进入候补的先后顺序；交接完成后候补计数要相应减少，最后一个持有者释放后资源回到无人持有。修复后请保证 go test -timeout=120s -count=1 ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/go-ecfc00-t017-01
- 仓库地址：https://github.com/11DingKing/go-ecfc00-t017-01.git
- parent SHA：56dfca6a235a8e123b538effbd6ffc88c4a81152

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-ecfc00-t017-01.git bug-repro
cd bug-repro
git checkout --detach 56dfca6a235a8e123b538effbd6ffc88c4a81152
go test ./internal/conflict -run "^TestReleasedVehicleGoesToMostUrgentWaiter$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/conflict -run "^TestReleasedVehicleGoesToMostUrgentWaiter$" -count=1 -v
=== RUN   TestReleasedVehicleGoesToMostUrgentWaiter
    priority_handoff_test.go:54: routine task got "vehicle:veh-a" while a critical task was waiting
--- FAIL: TestReleasedVehicleGoesToMostUrgentWaiter (0.02s)
FAIL
FAIL	hualong-patrol/internal/conflict	0.052s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/conflict -run "^TestReleasedVehicleGoesToMostUrgentWaiter$" -count=1 -v
=== RUN   TestReleasedVehicleGoesToMostUrgentWaiter
    priority_handoff_test.go:54: routine task got "vehicle:veh-a" while a critical task was waiting
--- FAIL: TestReleasedVehicleGoesToMostUrgentWaiter (0.01s)
FAIL
FAIL	hualong-patrol/internal/conflict	0.015s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./internal/conflict -run '^TestReleasedVehicleGoesToMostUrgentWaiter$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./...、go vet ./... 与 gofmt -l . 干净
持有者释放后 critical 任务先拿到车、候补里仍剩普通任务；critical 释放后普通任务拿到车、候补清零；最后释放后资源无人持有；既有候补优先级、取消出队与短信通知测试保持通过
