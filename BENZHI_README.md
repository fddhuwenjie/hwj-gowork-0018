# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0018`
- 项目名称：桥梁伸缩缝巡检闭环服务
- 项目说明：桥梁伸缩缝巡检闭环服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0018:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0018:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0018:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 桥梁伸缩缝巡检闭环服务

本服务提供桥梁伸缩缝的巡检闭环管理，包括伸缩缝登记、巡检记录提交、病害创建、维修派单、复验关闭以及桥梁风险汇总查询。

## 功能特性

- 伸缩缝登记
- 巡检记录提交
- 病害创建（支持低、中、高三个风险等级）
- 维修派单（同一病害仅允许一个进行中的维修单）
- 复验关闭（仅复验合格可关闭，高风险病害必须关联维修单后方可关闭）
- 按桥梁查询未关闭病害
- 桥梁风险摘要（按未关闭病害的最高等级计算）

## 技术栈

- Go 1.21+
- 标准库 HTTP JSON API
- 内存存储（线程安全）

## 快速开始

### 运行服务

```bash
go run ./cmd/server
```

服务默认监听 `:8080`。

### 接口示例

#### 登记伸缩缝

```bash
curl -X POST http://localhost:8080/joints \
  -H "Content-Type: application/json" \
  -d '{"bridge_id":"bridge-001","location":"北侧第3跨"}'
```

#### 提交巡检记录

```bash
curl -X POST http://localhost:8080/inspections \
  -H "Content-Type: application/json" \
  -d '{"joint_id":"<joint_id>","inspector":"张三","note":"表面有裂纹"}'
```

#### 创建病害

```bash
curl -X POST http://localhost:8080/diseases \
  -H "Content-Type: application/json" \
  -d '{"joint_id":"<joint_id>","bridge_id":"bridge-001","level":"高","description":"严重裂缝"}'
```

#### 维修派单

```bash
curl -X POST http://localhost:8080/diseases/<disease_id>/repair-orders \
  -H "Content-Type: application/json" \
  -d '{"assignee":"维修班组A"}'
```

#### 复验关闭

```bash
curl -X POST http://localhost:8080/diseases/<disease_id>/review \
  -H "Content-Type: application/json" \
  -d '{"result":"pass","note":"修复合格"}'
```

#### 查询未关闭病害

```bash
curl http://localhost:8080/bridges/bridge-001/diseases?status=open
```

#### 查询桥梁风险摘要

```bash
curl http://localhost:8080/bridges/bridge-001/risk-summary
```

## 测试

```bash
go test ./...
```

## 项目结构

```
.
├── cmd/server/           # 服务入口
├── internal/
│   ├── api/              # HTTP 处理器与路由
│   ├── model/            # 领域模型
│   ├── service/          # 业务服务层
│   └── store/            # 内存存储实现
├── go.mod
└── README.md
```

## 业务规则说明

1. **高风险病害**：创建后必须关联维修单才能进入处理中状态（`processing`），否则无法复验关闭。
2. **关闭**：仅复验结果为 `pass` 时病害状态变为 `closed`；已关闭病害不能重复派单或关闭。
3. **维修单**：同一病害只能存在一个进行中（`ongoing`）的维修单，重复派单将被拒绝。
4. **风险摘要**：根据桥梁下所有未关闭病害（`open` 或 `processing`）的最高风险等级计算，无未关闭病害时返回 `"无"`。

详细接口文档见各 handler 中的注释。
