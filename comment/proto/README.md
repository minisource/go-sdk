# Comment Service - Protocol Buffers

This directory contains the Protocol Buffer definitions for the Comment Service gRPC API.

## Prerequisites

1. Install Protocol Buffer Compiler (protoc):
   ```bash
   # macOS
   brew install protobuf
   
   # Ubuntu
   apt install -y protobuf-compiler
   
   # Windows (using Chocolatey)
   choco install protoc
   ```

2. Install Go plugins:
   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```

3. Add Go bin to PATH:
   ```bash
   export PATH="$PATH:$(go env GOPATH)/bin"
   ```

## Generate Go Code

From the `go-sdk/comment` directory:

```bash
protoc --proto_path=proto \
       --go_out=. \
       --go_opt=paths=source_relative \
       --go-grpc_out=. \
       --go-grpc_opt=paths=source_relative \
       proto/comment/v1/comment.proto
```

Or use the Makefile:

```bash
make proto
```

## Generated Files

After running protoc, the following files will be generated:

```
proto/comment/v1/
├── comment.proto        # Source protobuf definition
├── comment.pb.go        # Generated message types
└── comment_grpc.pb.go   # Generated gRPC client/server stubs
```

## API Reference

### CommentService

| Method | Description |
|--------|-------------|
| `CreateComment` | Create a new comment |
| `GetComment` | Get a comment by ID |
| `UpdateComment` | Update an existing comment |
| `DeleteComment` | Delete a comment |
| `ListComments` | List comments for an entity |
| `GetReplies` | Get replies to a comment |
| `AddReaction` | Add a reaction to a comment |
| `RemoveReaction` | Remove a reaction |
| `GetCommentCount` | Get comment count for an entity |

## Usage

### Client Usage

```go
import "github.com/minisource/go-sdk/comment"

// Create gRPC client
client, err := comment.NewGRPCClient(ctx, comment.GRPCConfig{
    Address:    "comment:5010",
    AuthClient: authClient,
    TenantID:   "tenant-123",
})
if err != nil {
    log.Fatal(err)
}
defer client.Close()

// Create comment
resp, err := client.Create(ctx, "", comment.CreateRequest{
    EntityType: "ticket",
    EntityID:   "ticket-123",
    Content:    "This is a comment",
    AuthorID:   "user-456",
    AuthorName: "John Doe",
})
```

### Server Implementation

The Comment Service needs to implement the `CommentServiceServer` interface:

```go
type CommentServiceServer interface {
    CreateComment(context.Context, *CreateCommentRequest) (*Comment, error)
    GetComment(context.Context, *GetCommentRequest) (*Comment, error)
    UpdateComment(context.Context, *UpdateCommentRequest) (*Comment, error)
    DeleteComment(context.Context, *DeleteCommentRequest) (*emptypb.Empty, error)
    ListComments(context.Context, *ListCommentsRequest) (*ListCommentsResponse, error)
    GetReplies(context.Context, *GetRepliesRequest) (*ListCommentsResponse, error)
    AddReaction(context.Context, *AddReactionRequest) (*emptypb.Empty, error)
    RemoveReaction(context.Context, *RemoveReactionRequest) (*emptypb.Empty, error)
    GetCommentCount(context.Context, *GetCommentCountRequest) (*CommentCountResponse, error)
}
```
