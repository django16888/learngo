# learngo

## Go 实现 gRPC 双向数据流

这个示例实现了一个最小可运行的 gRPC 双向流（bidirectional streaming）聊天服务：

- `api/proto/chat.proto`: 协议定义（`ChatService.Chat` 为双向流 RPC）
- `api/chatpb/`: 由 proto 生成的 Go 代码
- `cmd/server/main.go`: gRPC 服务端
- `cmd/client/main.go`: gRPC 客户端（并发发送 + 接收）
- `scripts/gen-proto.sh`: 生成 pb 代码脚本

### 1) 生成 pb 代码（可选）

仓库已包含生成后的代码，如需重新生成：

```bash
./scripts/gen-proto.sh
```

### 2) 启动服务端

```bash
go run ./cmd/server -addr :50051
```

### 3) 启动客户端

```bash
go run ./cmd/client -addr 127.0.0.1:50051 -user demo
```

运行后会看到客户端连续发送消息，同时异步接收服务端返回，体现双向流的特性。
