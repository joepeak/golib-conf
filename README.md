# Golib Conf

Go 语言配置管理库，提供统一的配置文件管理、日志配置和 Viper 集成。

## 功能特性

- 🔧 **统一配置管理**: 基于 Viper 的配置系统，支持多种配置源
- 📝 **多格式支持**: 支持 YAML、JSON、TOML 等配置文件格式
- 🌍 **环境变量**: 自动读取环境变量，支持前缀设置
- 📋 **命令行参数**: 集成 pflag，支持命令行参数覆盖
- 🔄 **热重载**: 支持配置文件变更监听和热重载
- 📊 **日志集成**: 内置 logrus 日志配置和轮转
- 🏗️ **分层配置**: 支持多环境配置（dev/test/prod）

## 快速开始

### 安装

```bash
go get github.com/joepeak/golib-conf
```

### 基本使用

```go
package main

import (
    "fmt"
    "github.com/joepeak/golib-conf"
)

func main() {
    // 配置会自动初始化（通过 init 函数）
    
    // 读取配置值
    port := conf.GetInt("server.port", 8080)
    host := conf.GetString("server.host", "localhost")
    
    fmt.Printf("Server: %s:%d\n", host, port)
}
```

### 配置文件示例

创建 `config/app.yml` 配置文件：

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  debug: true

database:
  driver: "mysql"
  host: "localhost"
  port: 3306
  name: "myapp"

log:
  level: "info"
  file: "logs/app.log"
  max_size: 100    # MB
  max_backups: 7
```

## 高级用法

### 命令行参数

```bash
# 指定配置文件路径
./app --confpath=/path/to/config --confname=myapp --conftype=yml

# 指定运行模式
./app --mode=prod

# 设置环境变量前缀
./app --prefix=MYAPP
```

### 环境变量

```bash
# 自动转换为配置键
export MYAPP_SERVER_HOST=0.0.0.0
export MYAPP_SERVER_PORT=9000
export MYAPP_DATABASE_HOST=db.example.com
```

### 程序中使用

```go
// 获取不同类型的配置值
port := conf.GetInt("server.port", 8080)
timeout := conf.GetDuration("server.timeout", 30*time.Second)
enabled := conf.GetBool("server.debug", false)
hosts := conf.GetStringSlice("cluster.hosts", []string{})

// 监听配置变化
conf.OnConfigChange(func() {
    log.Println("配置文件已更新")
})

// 获取所有配置
allConfig := conf.GetAll()
```

### 日志配置

```go
// 日志会自动配置，支持文件轮转
logrus.Info("应用启动成功")
logrus.WithFields(logrus.Fields{
    "user_id": 12345,
    "action": "login",
}).Info("用户登录")
```

## 配置优先级

从高到低的优先级顺序：

1. **显式设置** - `conf.Set()`
2. **命令行参数** - `--key=value`
3. **环境变量** - `PREFIX_KEY=value`
4. **配置文件** - `config/app.yml`
5. **默认值** - 代码中的默认值

## API 文档

### 核心函数

```go
// 获取配置值
func GetString(key string, defaultValue ...string) string
func GetInt(key string, defaultValue ...int) int
func GetBool(key string, defaultValue ...bool) bool
func GetStringSlice(key string, defaultValue ...[]string) []string
func GetDuration(key string, defaultValue ...time.Duration) time.Duration

// 设置配置值
func Set(key string, value interface{})

// 监听配置变化
func OnConfigChange(callback func())

// 获取所有配置
func GetAll() map[string]interface{}
```

## 项目结构

```
golib-conf/
├── conf.go          # 主配置文件
├── util.go          # 工具函数
├── remote/          # 远程配置支持
│   └── conf.go
├── go.mod
├── go.sum
└── README.md
```

## 依赖

- `github.com/spf13/viper` - 配置管理
- `github.com/spf13/pflag` - 命令行参数
- `github.com/sirupsen/logrus` - 日志库
- `github.com/fsnotify/fsnotify` - 文件监听
- `github.com/lestrrat-go/file-rotatelogs` - 日志轮转

## 示例项目

查看 `examples/` 目录中的完整示例：

- [基础配置示例](examples/basic/)
- [多环境配置](examples/multi-env/)
- [配置监听](examples/watcher/)

## 贡献

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支: `git checkout -b feature/amazing-feature`
3. 提交更改: `git commit -m 'Add amazing feature'`
4. 推送分支: `git push origin feature/amazing-feature`
5. 提交 Pull Request

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 作者

[@joepeak](https://github.com/joepeak)

## 更新日志

### v0.3.0
- ✨ 新增配置热重载功能
- 🔧 优化环境变量处理
- 📝 完善文档和示例

### v0.2.0
- 🎉 初始版本发布
- 📦 基础配置管理功能
