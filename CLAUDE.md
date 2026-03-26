# CoreDB — Claude Code 开发规范

## 项目定位

纯 Go 实现的分布式 KV 数据库，对标 RocksDB + Raft，无 CGo 依赖。

## 模块职责速查

| 路径 | 职责 |
|------|------|
| `internal/utils/arena.go` | 基于 Arena 的内存分配器，供 SkipList 使用 |
| `internal/utils/skiplist.go` | 无锁 SkipList，作为 MemTable 底层结构 |
| `internal/utils/bloom.go` | Bloom Filter，嵌入 SSTable filter block |
| `internal/utils/codec.go` | InternalKey 编码：`userKey \| seqNum(7B) \| type(1B)` |
| `internal/utils/cache.go` | LRU Block Cache |
| `internal/engine/memtable.go` | MemTable，包装 SkipList，带序列号 |
| `internal/engine/wal.go` | Write-Ahead Log，保证崩溃恢复 |
| `internal/engine/sstable/` | SSTable 构建 / 读取 / Block 编解码 |
| `internal/engine/compaction.go` | Leveled Compaction + TTL Filter |
| `internal/engine/iterator.go` | MergeIterator，多层归并 |
| `internal/engine/manifest.go` | Version / VersionEdit，管理 SSTable 元数据 |
| `internal/engine/snapshot.go` | 快照，给事务和 Raft 用 |
| `internal/engine/db.go` | 对外入口：Open / Close / Get / Put / Delete |
| `internal/txn/` | MVCC 事务：oracle 分配时间戳，watermark 管理 |
| `internal/raft/` | Raft 共识层 |

## 编码约定

- 包名与目录名一致，禁止 `utils` 包内部互相循环依赖
- InternalKey 格式：`len(userKey) varint | userKey | seqNum uint56 | valueType uint8`
- 错误处理：用 `fmt.Errorf("…: %w", err)`，不 panic（除非 arena OOM）
- 所有导出类型必须有 godoc 注释
- 测试文件放在同包内（`_test.go`），集成测试放 `testdata/`

## 开发顺序建议

1. `utils/arena` → `utils/skiplist` → `engine/memtable`
2. `utils/bloom` → `engine/sstable` → `engine/manifest`
3. `engine/wal` → `engine/db`（单机读写跑通）
4. `engine/compaction` → `engine/iterator`
5. `txn/` → `raft/`
