#!/bin/bash

echo "🐛 启动Go调试模式..."
echo "=================================="

# 检查Delve是否安装
if ! command -v dlv &> /dev/null; then
    echo "❌ 错误: Delve调试器未安装"
    echo "请运行: go install github.com/go-delve/delve/cmd/dlv@latest"
    exit 1
fi

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: Go未安装"
    exit 1
fi

# 检查依赖
echo "📦 检查依赖..."
go mod tidy

# 启动调试器
echo "🔍 启动Delve调试器..."
echo "调试命令说明:"
echo "  break main.main          - 在main函数设置断点"
echo "  break handler.HealthCheck - 在HealthCheck函数设置断点"
echo "  break service.(*todoServiceImpl).CreateTodo - 在CreateTodo方法设置断点"
echo "  continue                 - 继续执行"
echo "  next                     - 下一步"
echo "  step                     - 步入函数"
echo "  print variable_name      - 打印变量值"
echo "  vars                     - 查看所有变量"
echo "  goroutines              - 查看所有goroutine"
echo "  quit                     - 退出调试"
echo "=================================="

dlv debug main.go
