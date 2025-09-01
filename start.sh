#!/bin/bash

echo "🚀 启动Go Tiny Server..."
echo "=================================="

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: Go未安装，请先安装Go语言环境"
    exit 1
fi

# 检查依赖
echo "📦 检查依赖..."
go mod tidy

# 启动服务
echo "🔥 启动服务..."
echo "服务将在 http://localhost:8080 启动"
echo "按 Ctrl+C 停止服务"
echo "=================================="

go run main.go
