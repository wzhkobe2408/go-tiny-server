#!/bin/bash

echo "🏥 启动HealthCheck函数调试..."
echo "=================================="

# 检查Delve是否安装
if ! command -v dlv &> /dev/null; then
    echo "❌ 错误: Delve调试器未安装"
    exit 1
fi

echo "🔍 启动调试器，将在HealthCheck函数设置断点..."
echo ""
echo "调试步骤:"
echo "1. 程序启动后，在另一个终端运行: curl http://localhost:8080/health"
echo "2. 程序会在HealthCheck函数处停止"
echo "3. 使用调试命令查看变量和状态"
echo ""
echo "常用调试命令:"
echo "  continue (c)    - 继续执行"
echo "  next (n)        - 下一步"
echo "  step (s)        - 步入函数"
echo "  print (p)       - 打印变量"
echo "  vars            - 查看所有变量"
echo "  quit (q)        - 退出调试"
echo "=================================="

# 启动调试器并自动设置断点
dlv debug main.go --headless --listen=:2345 --api-version=2 --accept-multiclient &
DLV_PID=$!

# 等待调试器启动
sleep 2

# 连接到调试器并设置断点
echo "设置断点..."
dlv connect localhost:2345 << EOF
break handler.HealthCheck
continue
quit
EOF

echo "断点设置完成！现在可以开始调试了。"
echo "在另一个终端运行: curl http://localhost:8080/health"
echo "按任意键继续..."
read -n 1

# 清理
kill $DLV_PID 2>/dev/null
