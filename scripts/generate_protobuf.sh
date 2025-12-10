#!/bin/bash
PROTO_DIR=proto
OUT_DIR=internal/loader

protoc --go_out=$OUT_DIR --go_opt=paths=source_relative \
  $PROTO_DIR/appsinstalled.proto
