#!/usr/bin/env bash
set -e

protoc \
    --proto_path=api \
    --go_out=. \
    --go-grpc_out=. \
    api/gtrain/v1/gtrain.proto
