# Elastigo

Elastigo 是一个用 Go 语言实现的轻量级 Elasticsearch 替代方案，目标是 100% 兼容 Elasticsearch REST API，同时大幅降低资源消耗。无需 JVM，单一二进制文件即可运行。

## 特性

### 核心能力

- **完整的文档 CRUD** — 索引创建/删除/更新、文档增删改查、批量操作（_bulk API）
- **丰富的查询 DSL** — 50+ 种查询类型，包括 match、term、bool、range、fuzzy、wildcard、regexp、nested、span、geo、function_score、knn 等
- **聚合框架** — 44+ 种聚合类型，涵盖指标聚合、桶聚合和管道聚合
- **全文检索** — 基于 [Bluge](https://github.com/blugelabs/bluge) 引擎，支持自定义分析器（tokenizer、token filter、char filter）
- **向量搜索** — dense_vector 字段类型，支持 cosine、euclidean、dot_product 相似度的 k-NN 检索

### 分布式

- **多节点集群** — 基于 Hashicorp Raft 的一致性协议，支持 master/data/ingest 节点角色
- **分片与副本** — 可配置分片数和副本数，自动分片分配与均衡
- **节点发现** — 种子节点发现机制
- **跨节点复制** — 写操作自动复制到副本分片
- **故障恢复** — Peer recovery 协议

### 生产特性

- **安全认证** — TLS/SSL 加密传输，基于 RBAC 的用户和角色管理
- **索引生命周期管理 (ILM)** — 策略驱动的索引生命周期自动化
- **数据摄入管道 (Ingest)** — 可编排的文档预处理管道
- **快照与恢复** — 索引快照备份和恢复
- **事务日志 (Translog)** — 写前日志保障数据持久性
- **脚本引擎** — Painless 子集脚本支持
- **Scroll / PIT 搜索** — 深度分页支持
- **Cat API / 集群监控** — indices、nodes、shards、health 等运维接口

### API 兼容性

- 200+ REST API 端点
- 兼容现有 Elasticsearch 客户端库
- 100+ 高级 API 端点提供存根响应（ML、CCR、Transform 等）

## 快速开始

### 编译

```bash
make build
```

生成的二进制文件位于 `bin/esgo`。

### 运行

```bash
# 使用默认配置启动（端口 9200）
make run

# 或直接运行
./bin/esgo
```

### 验证

```bash
curl http://localhost:9200
```

## 配置

通过环境变量配置：

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| `ESGO_HTTP_PORT` | HTTP 服务端口 | `9200` |
| `ESGO_TRANSPORT_PORT` | 节点间通信端口 | `9300` |
| `ESGO_DATA_DIR` | 数据存储目录 | `data` |
| `ESGO_NODE_NAME` | 节点名称 | 主机名 |
| `ESGO_CLUSTER_NAME` | 集群名称 | `elasticsearch` |
| `ESGO_SEED_HOSTS` | 种子节点地址（逗号分隔） | 无 |
| `ESGO_NUM_SHARDS` | 默认主分片数 | `1` |
| `ESGO_NUM_REPLICAS` | 默认副本数 | `0` |
| `ESGO_TLS_ENABLED` | 启用 TLS | `false` |
| `ESGO_TLS_CERT` | TLS 证书文件路径 | 无 |
| `ESGO_TLS_KEY` | TLS 密钥文件路径 | 无 |
| `ESGO_AUTH_ENABLED` | 启用认证 | `false` |
| `ESGO_AUTH_USERNAME` | 认证用户名 | 无 |
| `ESGO_AUTH_PASSWORD` | 认证密码 | 无 |

### 多节点集群示例

```bash
# 节点 1
ESGO_NODE_NAME=node-1 ESGO_HTTP_PORT=9200 ESGO_TRANSPORT_PORT=9300 ./bin/esgo

# 节点 2
ESGO_NODE_NAME=node-2 ESGO_HTTP_PORT=9201 ESGO_TRANSPORT_PORT=9301 \
  ESGO_SEED_HOSTS=localhost:9300 ./bin/esgo
```

## 使用示例

```bash
# 创建索引
curl -X PUT http://localhost:9200/my-index -H 'Content-Type: application/json' -d '{
  "settings": { "number_of_shards": 1 },
  "mappings": { "properties": { "title": { "type": "text" }, "tags": { "type": "keyword" } } }
}'

# 索引文档
curl -X POST http://localhost:9200/my-index/_doc/1 -H 'Content-Type: application/json' -d '{
  "title": "Hello Elastigo", "tags": ["go", "search"]
}'

# 搜索
curl -X POST http://localhost:9200/my-index/_search -H 'Content-Type: application/json' -d '{
  "query": { "match": { "title": "hello" } }
}'

# 聚合
curl -X POST http://localhost:9200/my-index/_search -H 'Content-Type: application/json' -d '{
  "size": 0,
  "aggs": { "tag_count": { "terms": { "field": "tags" } } }
}'
```

## 测试

```bash
make test
```

## 项目结构

```
Elastigo/
├── cmd/esgo/          # 程序入口
├── internal/
│   ├── config/        # 配置管理
│   ├── server/        # HTTP 服务器
│   ├── rest/          # REST API 处理器
│   ├── index/         # 索引引擎（Bluge）
│   ├── mapping/       # 字段类型与映射
│   ├── document/      # 文档模型与批量解析
│   ├── search/        # 查询 DSL 与执行
│   │   └── agg/       # 聚合框架
│   ├── analysis/      # 文本分析器
│   ├── cluster/       # 集群状态管理
│   ├── transport/     # 节点间通信
│   ├── discovery/     # 节点发现
│   ├── recovery/      # 分片恢复
│   ├── replication/   # 写复制
│   ├── translog/      # 事务日志
│   ├── security/      # 认证与 RBAC
│   ├── snapshot/      # 快照与恢复
│   ├── ilm/           # 索引生命周期
│   ├── ingest/        # 摄入管道
│   ├── vector/        # 向量搜索
│   ├── script/        # 脚本引擎
│   ├── scroll/        # Scroll 游标
│   ├── sql/           # SQL 接口
│   └── watcher/       # 告警
└── tests/             # 集成测试
```

## 技术栈

- **搜索引擎**: [Bluge](https://github.com/blugelabs/bluge) — Go 原生全文搜索库
- **一致性协议**: [Hashicorp Raft](https://github.com/hashicorp/raft) + BoltDB
- **压缩**: Snappy
- **语言**: Go 1.25+

## License

MIT
