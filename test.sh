#!/bin/bash

echo "🧪 运行Go Todo Server测试..."
echo "=================================="

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: Go未安装"
    exit 1
fi

# 检查依赖
echo "📦 检查依赖..."
go mod tidy

echo ""
echo "🔍 运行Handler测试..."
go test ./handler -v

echo ""
echo "📊 生成测试覆盖率报告..."
go test ./handler -coverprofile=coverage.out
go tool cover -func=coverage.out

echo ""
echo "🌐 生成HTML覆盖率报告..."
go tool cover -html=coverage.out -o coverage.html

echo ""
echo "✅ 测试完成！"
echo "📁 覆盖率报告: coverage.html"
echo "=================================="
