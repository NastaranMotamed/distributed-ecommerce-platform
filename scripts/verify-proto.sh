#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
protoc -I proto --descriptor_set_out="$tmp/contracts.pb" proto/*.proto
protoc -I proto --go_out=paths=source_relative:"$tmp" --go-grpc_out=paths=source_relative:"$tmp" proto/auth.proto proto/catalog.proto
for file in auth.pb.go auth_grpc.pb.go catalog.pb.go catalog_grpc.pb.go; do
 cmp "proto/$file" "$tmp/$file"
done
printf 'Protobuf contracts and generated code verified.\n'
