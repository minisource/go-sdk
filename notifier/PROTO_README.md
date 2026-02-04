## Summary

This directory contains placeholder proto-generated files. The actual `.pb.go` files should be generated from the notifier service's proto definitions.

## How to Use

1. **Option 1: Copy from notifier service** (after generating proto files there):
   ```bash
   # In notifier project
   make proto
   
   # Copy generated files
   cp proto/notifier/v1/*.pb.go ../apiclients_go/notifier/
   ```

2. **Option 2: Generate directly** (if proto files are shared):
   ```bash
   protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       notifier/v1/notifier.proto
   ```

3. **Option 3: Use go:generate**:
   Add to a file in this directory:
   ```go
   //go:generate protoc --go_out=. --go-grpc_out=. ../../../notifier/proto/notifier/v1/notifier.proto
   ```

## Note

The `client.go` file references these proto-generated types. Once the proto files are generated, the import errors will be resolved.
