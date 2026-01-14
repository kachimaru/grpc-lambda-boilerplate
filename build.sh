#!/bin/bash

set -e

echo "ビルド中..."

GOOS=linux GOARCH=amd64 go build -o bootstrap go/cmd/lambda/api/default/main.go

echo "完了: bootstrap"
