# Go Todo Server 调试指南

本指南将帮助你使用 Delve 调试器来调试 Go Todo Server 项目。

## 🚀 快速开始

### 方法 1: 使用调试脚本（推荐）

```bash
# 启动HealthCheck函数调试
./debug_health.sh

# 或者启动完整调试
./debug.sh
```

### 方法 2: 手动启动调试器

```bash
# 启动调试器
dlv debug main.go

# 在调试器中设置断点
(dlv) break handler.HealthCheck
(dlv) continue
```

## 🔍 设置断点

### 在 HealthCheck 函数设置断点

```bash
(dlv) break handler.HealthCheck
```

### 在 main 函数设置断点

```bash
(dlv) break main.main
```

### 在 Todo 创建函数设置断点

```bash
(dlv) break service.(*todoServiceImpl).CreateTodo
```

### 在特定行设置断点

```bash
(dlv) break main.go:25
```

## 📋 常用调试命令

| 命令                  | 简写 | 说明                 |
| --------------------- | ---- | -------------------- |
| `break <function>`    | `b`  | 在函数处设置断点     |
| `break <file>:<line>` | `b`  | 在指定行设置断点     |
| `continue`            | `c`  | 继续执行到下一个断点 |
| `next`                | `n`  | 下一步（不进入函数） |
| `step`                | `s`  | 步入函数             |
| `stepout`             | `so` | 步出当前函数         |
| `print <variable>`    | `p`  | 打印变量值           |
| `vars`                |      | 查看所有变量         |
| `locals`              |      | 查看局部变量         |
| `args`                |      | 查看函数参数         |
| `goroutines`          |      | 查看所有 goroutine   |
| `stack`               |      | 查看调用栈           |
| `list`                | `l`  | 显示当前代码         |
| `clear <breakpoint>`  |      | 清除断点             |
| `clearall`            |      | 清除所有断点         |
| `quit`                | `q`  | 退出调试器           |

## 🧪 调试 HealthCheck 函数

### 步骤 1: 启动调试器

```bash
./debug_health.sh
```

### 步骤 2: 在另一个终端触发断点

```bash
curl http://localhost:8080/health
```

### 步骤 3: 在调试器中查看状态

```bash
(dlv) vars                    # 查看所有变量
(dlv) print r                # 查看HTTP请求对象
(dlv) print w                # 查看HTTP响应对象
(dlv) next                   # 执行下一步
(dlv) print request          # 查看请求变量
```

## 🔧 调试配置

### VS Code 配置

如果你使用 VS Code，项目已包含`.vscode/launch.json`配置文件：

1. 在 VS Code 中打开项目
2. 按`F5`或点击调试按钮
3. 选择"Launch Go Server"配置
4. 在代码中点击行号左侧设置断点
5. 开始调试

### 断点位置建议

- **`handler/health.go:19`** - 在设置 Content-Type 之前
- **`handler/health.go:20`** - 在 JSON 编码之前
- **`main.go:25`** - 在路由配置之前

## 🐛 常见问题

### 1. 断点不生效

- 确保使用`dlv debug`而不是`go run`
- 检查函数名是否正确
- 确保代码已编译

### 2. 无法连接到调试器

- 检查端口是否被占用
- 确保防火墙允许连接
- 重启调试器

### 3. 变量值显示不正确

- 使用`print`命令而不是`p`
- 检查变量名拼写
- 确保在正确的断点位置

## 📚 高级调试技巧

### 条件断点

```bash
(dlv) break handler.HealthCheck
(dlv) condition 1 r.Method == "GET"
```

### 表达式求值

```bash
(dlv) print time.Now().Format(time.RFC3339)
(dlv) print len(h.todoService.GetAllTodos())
```

### 调用栈分析

```bash
(dlv) stack
(dlv) goroutines
```

## 🎯 调试示例

### 完整调试会话示例

```bash
$ dlv debug main.go

(dlv) break handler.HealthCheck
Breakpoint 1 set at 0x12345678 for handler.HealthCheck() ./handler/health.go:19

(dlv) continue
> handler.HealthCheck() ./handler/health.go:19 (hits goroutine(6):1 total:1)
    14: func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
    15:         w.Header().Set("Content-Type", "application/json")
    16:         json.NewEncoder(w).Encode(map[string]string{
    17:                 "status": "healthy",
    18:                 "time":   time.Now().Format(time.RFC3339),
    19:=>         })
    20: }

(dlv) print r.Method
"GET"

(dlv) print r.URL.Path
"/health"

(dlv) next
> handler.HealthCheck() ./handler/health.go:20
    15:         w.Header().Set("Content-Type", "application/json")
    16:         json.NewEncoder(w).Encode(map[string]string{
    17:                 "status": "healthy",
    18:                 "time":   time.Now().Format(time.RFC3339),
    19:         })
    20: }

(dlv) continue
```

现在你可以开始调试你的 Go Todo Server 了！记得在 HealthCheck 函数中设置断点，然后触发请求来测试调试功能。
