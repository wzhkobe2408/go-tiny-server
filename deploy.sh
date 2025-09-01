#!/bin/bash

# Go Tiny Server 部署脚本
# 使用方法: ./deploy.sh [start|stop|restart|logs|status|clean]

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_message() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}  Go Tiny Server 部署脚本${NC}"
    echo -e "${BLUE}================================${NC}"
}

# 检查Docker是否安装
check_docker() {
    if ! command -v docker &> /dev/null; then
        print_error "Docker 未安装，请先安装 Docker"
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose 未安装，请先安装 Docker Compose"
        exit 1
    fi
    
    print_message "Docker 环境检查通过"
}

# 启动服务
start_services() {
    print_message "正在启动服务..."
    docker-compose up -d
    
    print_message "等待服务启动..."
    sleep 10
    
    # 检查服务状态
    if docker-compose ps | grep -q "Up"; then
        print_message "服务启动成功！"
        print_message "应用地址: http://localhost:8080"
        print_message "健康检查: http://localhost:8080/health"
        print_message "API文档: http://localhost:8080/todos"
    else
        print_error "服务启动失败，请检查日志"
        docker-compose logs
        exit 1
    fi
}

# 停止服务
stop_services() {
    print_message "正在停止服务..."
    docker-compose down
    print_message "服务已停止"
}

# 重启服务
restart_services() {
    print_message "正在重启服务..."
    docker-compose restart
    print_message "服务重启完成"
}

# 查看日志
show_logs() {
    print_message "显示服务日志..."
    docker-compose logs -f
}

# 显示状态
show_status() {
    print_message "服务状态:"
    docker-compose ps
}

# 清理服务
clean_services() {
    print_warning "这将删除所有容器、网络和卷，数据将丢失！"
    read -p "确定要继续吗？(y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        print_message "正在清理服务..."
        docker-compose down -v --remove-orphans
        docker system prune -f
        print_message "清理完成"
    else
        print_message "取消清理操作"
    fi
}

# 健康检查
health_check() {
    print_message "执行健康检查..."
    
    if curl -s http://localhost:8080/health > /dev/null; then
        print_message "应用健康检查通过"
    else
        print_error "应用健康检查失败"
        return 1
    fi
    
    if curl -s http://localhost:8080/todos > /dev/null; then
        print_message "API端点检查通过"
    else
        print_error "API端点检查失败"
        return 1
    fi
    
    print_message "所有健康检查通过！"
}

# 显示帮助信息
show_help() {
    echo "使用方法: $0 [命令]"
    echo ""
    echo "可用命令:"
    echo "  start    启动服务"
    echo "  stop     停止服务"
    echo "  restart  重启服务"
    echo "  logs     查看日志"
    echo "  status   显示状态"
    echo "  health   健康检查"
    echo "  clean    清理所有数据"
    echo "  help     显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 start    # 启动服务"
    echo "  $0 logs     # 查看日志"
    echo "  $0 stop     # 停止服务"
}

# 主函数
main() {
    print_header
    
    # 检查Docker环境
    check_docker
    
    # 检查参数
    case "${1:-start}" in
        start)
            start_services
            ;;
        stop)
            stop_services
            ;;
        restart)
            restart_services
            ;;
        logs)
            show_logs
            ;;
        status)
            show_status
            ;;
        health)
            health_check
            ;;
        clean)
            clean_services
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            print_error "未知命令: $1"
            show_help
            exit 1
            ;;
    esac
}

# 执行主函数
main "$@"
