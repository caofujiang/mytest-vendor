# 私有环境 Vendor 包本地运行和开发测试完整案例

## 项目结构

```
mytest/
├── go.mod                    # 项目模块配置文件
├── go.sum                    # 依赖校验和
├── main.go                   # 主程序入口
├── pkg/
│   └── myutil/
│       └── util.go          # 本地包示例
├── local/                    # 本地私有包开发目录
│   └── myprivaterepo.com/
│       └── myorg/
│           └── mypackage/   # 私有包源码
│               ├── go.mod
│               ├── processor.go
│               └── config.go
└── vendor/                   # Vendor 依赖目录
    ├── modules.txt          # Vendor 依赖清单
    └── myprivaterepo.com/
        └── myorg/
            └── mypackage/   # 私有包副本
                ├── config.go
                └── processor.go
```

## 配置说明

### 1. 主项目 go.mod 配置

```go
module mytest

go 1.25.4

require (
    github.com/caofujiang/testvendor v0.0.0-00010101000000-000000000000
    myprivaterepo.com/myorg/mypackage v1.0.0
)

require github.com/google/uuid v1.6.0 // indirect

replace myprivaterepo.com/myorg/mypackage => ./local/myprivaterepo.com/myorg/mypackage
replace github.com/caofujiang/testvendor => /tmp/testvendor
```

**关键点：**
- `require` 声明依赖的私有包
- `replace` 指向本地开发目录 `./local/...` 或远程仓库的本地克隆
- **不要**将 replace 指向 vendor 目录

### 2. 私有包 go.mod 配置

```go
module myprivaterepo.com/myorg/mypackage

go 1.25.4
```

### 3. vendor/modules.txt 自动生成

```
# github.com/caofujiang/testvendor v0.0.0-00010101000000-000000000000
## explicit; go 1.25.4
github.com/caofujiang/testvendor
# github.com/caofujiang/testvendor => /tmp/testvendor

# myprivaterepo.com/myorg/mypackage v1.0.0 => ./local/myprivaterepo.com/myorg/mypackage
## explicit; go 1.25.4
myprivaterepo.com/myorg/mypackage
# myprivaterepo.com/myorg/mypackage => ./local/myprivaterepo.com/myorg/mypackage
```

## 使用方式

### 方式一：使用 vendor 目录（离线/私有环境）

```bash
# 使用 vendor 模式运行
go run -mod=vendor main.go

# 使用 vendor 模式构建
go build -mod=vendor -o myapp main.go
```

### 方式二：开发测试模式

```bash
# 开发时直接运行（使用 local 目录）
go run main.go

# 或明确使用 mod 模式
go run -mod=mod main.go
```

### 方式三：更新 vendor 依赖

```bash
# 修改 local 目录中的私有包后，更新 vendor
go mod tidy
go mod vendor
```

## 私有包开发流程

### 1. 创建新的私有包

```bash
# 在 local 目录下创建包结构
mkdir -p local/yourdomain.com/yourorg/yourpackage
```

### 2. 编写私有包代码

创建 `local/yourdomain.com/yourorg/yourpackage/go.mod`:
```go
module yourdomain.com/yourorg/yourpackage

go 1.25.4
```

创建包代码文件（如 `handler.go`）:
```go
package yourpackage

func ProcessData(data string) string {
    return "processed: " + data
}
```

### 3. 在主项目中引用私有包

更新主项目 `go.mod`:
```go
require yourdomain.com/yourorg/yourpackage v1.0.0

replace yourdomain.com/yourorg/yourpackage => ./local/yourdomain.com/yourorg/yourpackage
```

在代码中导入使用:
```go
import "yourdomain.com/yourorg/yourpackage"

func main() {
    result := yourpackage.ProcessData("test")
    fmt.Println(result)
}
```

### 4. 更新 vendor 目录

```bash
go mod tidy
go mod vendor
```

## 引用远程私有包（克隆方式）

### 方案一：使用本地克隆的仓库

**步骤 1：克隆远程仓库**
```bash
cd /tmp
git clone https://github.com/caofujiang/testvendor.git
```

**步骤 2：配置 go.mod**
```go
require github.com/caofujiang/testvendor v0.0.0-00010101000000-000000000000

replace github.com/caofujiang/testvendor => /tmp/testvendor
```

**步骤 3：重新生成 vendor**
```bash
rm -rf vendor
go mod vendor
```

**步骤 4：验证远程最新代码**
```bash
# 检查 vendor 目录中的代码是否为最新
cat vendor/github.com/caofujiang/testvendor/myvendor.go
```

### 方案二：使用 go get 获取最新版本

```bash
# 获取最新版本
go get github.com/caofujiang/testvendor@latest

# 生成 vendor
go mod vendor
```

### 方案三：清除模块缓存

**只清除特定模块缓存（推荐）：**
```bash
# 查看模块缓存路径
go env GOMODCACHE

# 只清除 testvendor 模块缓存
rm -rf /Users/admin/go/pkg/mod/github.com/caofujiang/testvendor*

# 重新获取依赖
go get github.com/caofujiang/testvendor@latest
go mod vendor
```

**注意：避免使用 `go clean -modcache`，因为它会清空整个全局缓存**

## 测试验证

### 运行示例程序

```bash
# 使用 vendor 模式运行
go run -mod=vendor main.go
```

**预期输出：**
```
=== 私有环境 Vendor 包本地运行示例 ===

1. 使用本地 pkg 包:
[APP] [2026-04-07 10:37:09] Hello, World!
[APP] [2026-04-07 10:37:09] This is a test message

2. 使用私有 vendor 包 (mypackage):
[2026-04-07 10:37:09] [DataProcessor v1.0.0] Processing: Sample data for processing

3. 使用私有包的配置功能:
配置信息:
{
  "environment": "development",
  "debug": true,
  "settings": {
    "cache": "redis",
    "database": "mysql"
  }
}

4. 完整流程示例:
环境: development
调试模式: true
处理结果: [2026-04-07 10:37:09] [DataProcessor v1.0.0] Processing: Test data

5. 测试 github.com/caofujiang/testvendor 包:
testvendor 包导入成功！
包路径: github.com/caofujiang/testvendor
包名: mypackage2

调用 testvendor.MyFunc():
MyFunc  Hello and welcome, 1d131e40-0e37-4b09-a3fb-c9d9e7821e61!
```

### 测试私有包

```bash
# 测试 local 目录中的私有包
go test ./local/myprivaterepo.com/myorg/mypackage

# 测试 vendor 目录中的私有包
go test -mod=vendor ./vendor/myprivaterepo.com/myorg/mypackage
```

## 常用命令

```bash
# 初始化项目
go mod init mytest

# 添加依赖
go mod tidy

# 生成 vendor 目录
go mod vendor

# 验证依赖
go mod verify

# 查看依赖树
go mod graph

# 查看所有依赖
go list -m all

# 清除特定模块缓存（推荐）
rm -rf $(go env GOMODCACHE)/github.com/username/package*

# 查看模块缓存路径
go env GOMODCACHE
```

## 注意事项

1. ✅ **replace 指向 local 目录或本地克隆的仓库，不要指向 vendor 目录**
   - ❌ 错误：`replace ... => ./vendor/...`
   - ✅ 正确：`replace ... => ./local/...`
   - ✅ 正确：`replace ... => /tmp/clone-repo`

2. ✅ **开发流程**
   - 在 `local/` 目录中开发和修改私有包
   - 修改后运行 `go mod tidy && go mod vendor` 更新 vendor

3. ✅ **生产环境**
   - 使用 `go run -mod=vendor` 或 `go build -mod=vendor`
   - 确保 vendor 目录已提交到版本控制

4. ✅ **版本管理**
   - 私有包版本号可以自定义（如 v1.0.0）
   - 更新私有包后无需更改版本号，只需重新 vendor

5. ✅ **环境变量**
   - 确保 `GO111MODULE=on`（Go 1.16+ 默认开启）
   - 私有仓库可设置 `GOPRIVATE` 环境变量

6. ✅ **缓存管理**
   - 避免使用 `go clean -modcache`（会清空所有缓存）
   - 推荐使用 `rm -rf $(go env GOMODCACHE)/package/path` 只清除特定模块

7. ✅ **远程包处理**
   - 使用 `git clone` 获取最新代码
   - 通过 `replace` 指向本地克隆的仓库
   - 确保远程仓库的公有函数名首字母大写

## 常见问题

**Q: 为什么不能将 replace 指向 vendor 目录？**
```
A: Go 不允许 replace 指向 vendor 目录内部，这会导致循环依赖。
   正确做法是 replace 指向项目内的其他目录（如 local/），
   或指向本地克隆的远程仓库，然后通过 go mod vendor 将依赖复制到 vendor 目录。
```

**Q: 如何更新私有包？**
```bash
# 1. 修改 local 目录中的私有包代码
# 2. 更新 vendor 目录
go mod tidy
go mod vendor
```

**Q: 如何添加新的私有包？**
```bash
# 1. 在 local 目录创建新包
# 2. 在 go.mod 中添加 require 和 replace
# 3. 更新 vendor
go mod tidy
go mod vendor
```

**Q: 如何删除私有包？**
```bash
# 1. 从代码中移除 import
# 2. 从 go.mod 中移除 require 和 replace
# 3. 更新依赖
go mod tidy
go mod vendor
```

**Q: vendor 目录需要提交到 Git 吗？**
```
A: 建议提交。这样可以：
   - 确保团队使用相同版本的依赖
   - 支持离线构建
   - 加快 CI/CD 构建速度
```

**Q: 如何只清除特定模块的缓存？**
```bash
# 查看模块缓存路径
go env GOMODCACHE

# 只清除特定模块
rm -rf /Users/admin/go/pkg/mod/github.com/username/package*

# 或使用变量方式
rm -rf $(go env GOMODCACHE)/github.com/username/package*
```

**Q: 远程私有包的函数无法调用怎么办？**
```
A: 检查以下几点：
   1. 函数名是否首字母大写（公有函数）
   2. 是否已克隆最新代码
   3. 是否正确配置了 replace 指令
   4. 是否重新生成了 vendor 目录
```

## 最佳实践

1. **目录结构规范**
   - `local/` - 存放本地开发的私有包
   - `vendor/` - 自动生成的依赖副本
   - `pkg/` - 项目内部公共包

2. **开发工作流**
   ```
   克隆远程仓库 → 配置 replace → go mod vendor → 开发测试 → 提交代码
   ```

3. **团队协作**
   - 将 `local/` 和 `vendor/` 都提交到版本控制
   - 团队成员直接使用 vendor 目录构建
   - 修改私有包后及时通知团队更新

4. **CI/CD 配置**
   ```bash
   # 构建命令
   go build -mod=vendor -o app main.go
   
   # 测试命令
   go test -mod=vendor ./...
   ```

5. **远程包管理**
   - 定期 `git pull` 更新本地克隆的仓库
   - 使用 `go get -u` 获取最新版本
   - 通过 `replace` 指令指向本地克隆

## 总结

这个案例展示了如何在 Go 项目中使用 vendor 模式管理私有包：

1. **local 目录**：存放私有包源码，用于开发
2. **replace 指令**：将私有包路径映射到 local 目录或本地克隆的仓库
3. **vendor 目录**：自动生成的依赖副本，用于生产环境
4. **开发流程**：修改 local → go mod vendor → 使用 vendor 构建

### 远程私有包处理要点

1. **克隆远程仓库**：使用 `git clone` 获取最新代码
2. **配置 replace**：指向本地克隆的仓库路径
3. **重新生成 vendor**：删除旧的 vendor 目录并重新生成
4. **验证代码**：确保 vendor 目录中的代码是最新版本

这种方式既支持本地开发测试，又支持离线环境部署，是管理私有依赖的理想方案。
