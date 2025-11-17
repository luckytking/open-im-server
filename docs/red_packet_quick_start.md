# OpenIM 红包系统快速开始

## 📦 系统架构

OpenIM 红包系统采用微服务架构，与 OpenIM 现有服务无缝集成，支持高并发、高可用的红包收发功能。

```
┌─────────────┐
│   客户端     │
└──────┬──────┘
       │
┌──────▼──────┐
│  API 网关   │
└──────┬──────┘
       │
┌──────▼────────────────────┐
│    红包 RPC 服务           │
│  ┌─────────────────────┐  │
│  │ 发送红包              │  │
│  │ 领取红包              │  │
│  │ 查询红包              │  │
│  │ 退款红包              │  │
│  └─────────────────────┘  │
└──────┬────────────────────┘
       │
   ┌───┴────┐
   │        │
┌──▼──┐  ┌─▼──┐
│Redis│  │MongoDB│
└─────┘  └────┘
```

## 🚀 快速部署

### 1. 环境要求
- Go 1.22+
- MongoDB 4.4+
- Redis 6.0+
- OpenIM Server v3.x

### 2. 编译服务

```bash
# 编译红包 RPC 服务
cd cmd/openim-rpc/openim-rpc-redpacket
go build -o openim-rpc-redpacket main.go

# 或使用 Mage 构建
mage build
```

### 3. 配置文件

编辑 `config/openim-rpc-redpacket.yml`：

```yaml
rpcPort: [ 10900 ]
prometheusPort: [ 20900 ]
rpcRegisterName:
  redPacket: redPacket
enableConcurrencyLimiter: true
concurrencyLimit: 1000
```

### 4. 启动服务

```bash
# 启动红包 RPC 服务
./openim-rpc-redpacket --port 10900 --prometheus_port 20900

# 或使用 Docker
docker run -d \
  --name openim-rpc-redpacket \
  -p 10900:10900 \
  -p 20900:20900 \
  -e MONGO_URI=mongodb://localhost:27017 \
  -e REDIS_ADDR=localhost:6379 \
  openim/openim-rpc-redpacket:latest
```

### 5. 数据库初始化

```javascript
// MongoDB 创建索引
use openim;

// 红包主表索引
db.red_packet.createIndex({"red_packet_id": 1}, {unique: true});
db.red_packet.createIndex({"sender_user_id": 1, "create_time": -1});
db.red_packet.createIndex({"conversation_id": 1, "create_time": -1});
db.red_packet.createIndex({"status": 1, "expire_time": 1});

// 领取记录表索引
db.red_packet_record.createIndex({"red_packet_id": 1, "receiver_id": 1}, {unique: true});
db.red_packet_record.createIndex({"receiver_id": 1, "recv_time": -1});
db.red_packet_record.createIndex({"red_packet_id": 1, "recv_time": 1});

// 统计表索引
db.red_packet_statistics.createIndex({"user_id": 1}, {unique: true});
```

## 📡 API 使用示例

### 1. 发送红包

```bash
curl -X POST http://localhost:10002/red_packet/send \
  -H "Content-Type: application/json" \
  -H "token: YOUR_TOKEN" \
  -d '{
    "recvID": "group_001",
    "sessionType": 3,
    "packetType": 2,
    "totalAmount": 10000,
    "totalCount": 10,
    "greeting": "恭喜发财，大吉大利！",
    "conversationID": "conv_001"
  }'
```

**响应**：
```json
{
  "errCode": 0,
  "errMsg": "success",
  "data": {
    "redPacketID": "RP_1234567890",
    "createTime": 1700000000,
    "expireTime": 1700086400
  }
}
```

### 2. 领取红包

```bash
curl -X POST http://localhost:10002/red_packet/receive \
  -H "Content-Type: application/json" \
  -H "token: YOUR_TOKEN" \
  -d '{
    "redPacketID": "RP_1234567890"
  }'
```

**响应**：
```json
{
  "errCode": 0,
  "errMsg": "success",
  "data": {
    "recordID": "RECORD_001",
    "amount": 1500,
    "recvTime": 1700000100,
    "isLuckiest": false,
    "recvSequence": 1
  }
}
```

### 3. 查询红包详情

```bash
curl -X POST http://localhost:10002/red_packet/detail \
  -H "Content-Type: application/json" \
  -H "token: YOUR_TOKEN" \
  -d '{
    "redPacketID": "RP_1234567890"
  }'
```

### 4. 获取发送列表

```bash
curl -X POST http://localhost:10002/red_packet/sent_list \
  -H "Content-Type: application/json" \
  -H "token: YOUR_TOKEN" \
  -d '{
    "offset": 0,
    "limit": 20
  }'
```

### 5. 获取领取列表

```bash
curl -X POST http://localhost:10002/red_packet/received_list \
  -H "Content-Type: application/json" \
  -H "token: YOUR_TOKEN" \
  -d '{
    "offset": 0,
    "limit": 20
  }'
```

### 6. 获取统计信息

```bash
curl -X POST http://localhost:10002/red_packet/statistics \
  -H "Content-Type: application/json" \
  -H "token: YOUR_TOKEN" \
  -d '{}'
```

## 🎯 核心功能

### 1. 红包类型

#### 普通红包（固定金额）
- 金额平均分配
- 适合单聊或小型群聊
- `packetType: 1`

#### 拼手气红包（随机金额）
- 采用二倍均值算法
- 保证公平性和随机性
- 自动计算手气最佳
- `packetType: 2`

### 2. 会话类型

- **单聊红包**：`sessionType: 1`，`totalCount: 1`
- **群聊红包**：`sessionType: 3`，`totalCount: 1-100`

### 3. 金额限制

- 最小金额：0.01元（1分）
- 最大金额：2000元（200000分）
- 最小个数：1个
- 最大个数：100个

## ⚡ 高并发特性

### 1. 分布式锁
使用 Redis 分布式锁防止并发领取同一红包：
```
RED_PACKET_LOCK:{redPacketID}
```

### 2. 缓存策略
- 红包详情缓存（24小时）
- 剩余金额/数量 Redis 原子操作
- 已领取用户集合（Redis Set）

### 3. 性能指标
- 支持 1万+ QPS 并发领取
- 平均响应时间 < 50ms
- 99% 请求 < 200ms

## 🔒 安全机制

1. **防重复领取**：Redis Set 记录已领取用户
2. **防超发**：分布式锁 + 原子操作
3. **金额校验**：严格校验红包金额和数量
4. **过期机制**：24小时后自动退款

## 📊 监控指标

访问 Prometheus 指标：
```
http://localhost:20900/metrics
```

关键指标：
- `red_packet_send_total`：红包发送总数
- `red_packet_receive_total`：红包领取总数
- `red_packet_duration_seconds`：接口响应时间
- `red_packet_errors_total`：错误总数

## 🛠️ 常见问题

### Q1: 红包领取失败？
**A**: 检查以下几点：
- 红包是否已过期（24小时）
- 红包是否已领完
- 用户是否已领取过
- Redis 连接是否正常

### Q2: 如何退款？
**A**: 红包24小时后自动退款，或调用退款接口：
```bash
curl -X POST http://localhost:10002/red_packet/refund \
  -H "token: YOUR_TOKEN" \
  -d '{"redPacketID": "RP_xxx", "reason": "退款原因"}'
```

### Q3: 如何扩容？
**A**: 
- RPC服务支持水平扩展
- MongoDB 使用 Replica Set
- Redis 使用 Cluster 模式

## 📝 开发指南

### 项目结构
```
open-im-server/
├── cmd/openim-rpc/openim-rpc-redpacket/    # 服务入口
├── internal/rpc/redpacket/                  # RPC实现
│   ├── redpacket.go                         # 核心逻辑
│   └── notification.go                      # 消息通知
├── pkg/common/storage/
│   ├── model/red_packet.go                  # 数据模型
│   ├── database/mgo/red_packet.go           # MongoDB DAO
│   ├── cache/redis/red_packet.go            # Redis缓存
│   └── controller/red_packet.go             # 业务控制层
├── internal/api/red_packet.go               # HTTP API
├── pkg/apistruct/red_packet.go              # API结构体
└── config/openim-rpc-redpacket.yml          # 配置文件
```

### 核心算法

**二倍均值法**：
```go
// 计算平均值
avg := remainAmount / remainCount

// 最大可领取金额 = 平均值 × 2
maxAmount := avg * 2

// 随机领取 (1分, maxAmount]
amount := rand.Int63n(maxAmount-1) + 1
```

## 📖 更多文档

- [完整设计文档](./red_packet_system_design.md)
- [API 接口文档](./api/red_packet_api.md)
- [数据库设计](./database/red_packet_schema.md)

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 License

Apache License 2.0
