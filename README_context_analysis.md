# Go代码上下文分析系统

这是一个用于分析Go代码结构的自动化系统，特别针对跨分支的代码测试场景设计。系统能够通过AST（抽象语法树）分析提取完整的上下文数据结构，解决第三方依赖和字段变更带来的挑战。

## 功能特性

- 🔍 **AST分析**: 通过抽象语法树深度分析Go代码结构
- 📦 **依赖管理**: 自动处理第三方依赖和模块导入
- 🌳 **结构体解析**: 递归解析结构体字段，包括嵌套结构和循环引用
- 🔄 **跨分支支持**: 支持从Git仓库不同分支获取代码进行分析
- 📊 **详细报告**: 生成包含字段类型、标签、关系的完整分析报告
- 🚀 **RESTful API**: 提供HTTP接口支持远程调用
- ⚡ **深度控制**: 可配置的最大嵌套深度，控制输出数据大小
- 🔧 **灵活配置**: 支持环境变量、请求头、命令行参数配置

## 系统架构

```
backend/
├── api/
│   ├── ctxmeta.go          # 核心分析逻辑
│   ├── ctxmeta_test.go     # 单元测试
│   └── route.go            # HTTP路由定义
demo/
└── context_analysis_demo.go # 演示脚本
```

## 核心组件

### 1. ContextMetaInfo
存储分析结果的主要数据结构：
```go
type ContextMetaInfo struct {
    Branch       string                 `json:"branch"`        // Git分支名
    CommitSHA    string                 `json:"commit_sha"`    // 提交哈希
    RepoURL      string                 `json:"repo_url"`      // 仓库URL
    Timestamp    string                 `json:"timestamp"`     // 分析时间戳
    ModulePath   string                 `json:"module_path"`   // Go模块路径
    Dependencies []string               `json:"dependencies"`  // 依赖列表
    RootStruct   *FieldInfo            `json:"root_struct"`   // 根结构体信息
    AllStructs   map[string]*FieldInfo `json:"all_structs"`   // 所有结构体映射
    MaxDepth     int                   `json:"maxDepth"`      // 配置的最大深度
    ActualDepth  int                   `json:"actualDepth"`   // 实际分析深度
    TruncatedAt  int                   `json:"truncatedAt"`   // 截断深度
}
```

### 2. FieldInfo
描述结构体字段的详细信息：
```go
type FieldInfo struct {
    Name     string                 `json:"name"`      // 字段名
    Type     string                 `json:"type"`      // 字段类型
    Tag      string                 `json:"tag"`       // 结构体标签
    IsPtr    bool                   `json:"is_ptr"`    // 是否为指针
    IsSlice  bool                   `json:"is_slice"`  // 是否为切片
    IsMap    bool                   `json:"is_map"`    // 是否为映射
    KeyType  string                 `json:"key_type"`  // 映射键类型
    Children map[string]*FieldInfo  `json:"children"`  // 子字段
    Truncated bool                  `json:"truncated"` // 是否因深度限制被截断
}
```

### 3. CodeAnalyzer
代码分析器，提供分析功能：
```go
type CodeAnalyzer struct {
    RootPath     string // 代码根路径
    MaxDepth     int    // 最大分析深度
    CurrentDepth int    // 当前分析深度
}
```

## 深度控制配置

### 默认配置
- **默认最大深度**: 3层
- **深度范围**: 1-10层
- **超过深度的字段**: 标记为 `truncated: true`

### 配置方式

#### 1. 环境变量
```bash
export ANALYSIS_MAX_DEPTH=5
```

#### 2. HTTP请求头
```bash
curl -X POST http://localhost:8080/api/context-meta \
  -H "Content-Type: application/json" \
  -H "X-Max-Depth: 4" \
  -d '{"object_kind": "push", ...}'
```

#### 3. 命令行参数（演示脚本）
```bash
go run context_analysis_demo.go /path/to/project 5
```

#### 4. 代码配置
```go
analyzer := api.NewCodeAnalyzerWithDepth("/path/to/project", 4)
```

### 配置优先级
1. HTTP请求头 `X-Max-Depth`（优先级最高）
2. 环境变量 `ANALYSIS_MAX_DEPTH`
3. 代码中指定的深度
4. 默认深度 3

## API接口

### POST /api/context-meta
分析Git仓库中的代码上下文

**请求体**:
```json
{
    "object_kind": "push",
    "project": {
        "git_http_url": "https://github.com/example/repo.git"
    },
    "ref": "refs/heads/main"
}
```

**请求头** (可选):
```
X-Max-Depth: 4
```

**响应**:
```json
{
    "branch": "main",
    "commit_sha": "abc123...",
    "repo_url": "https://github.com/example/repo.git",
    "timestamp": "2024-01-01T12:00:00Z",
    "module_path": "github.com/example/repo",
    "dependencies": ["github.com/gin-gonic/gin", "..."],
    "maxDepth": 4,
    "actualDepth": 3,
    "root_struct": {
        "name": "User",
        "type": "User",
        "children": {
            "ID": {
                "name": "ID",
                "type": "int64",
                "tag": "json:\"id\" db:\"id\""
            },
            "Profile": {
                "name": "Profile",
                "type": "UserProfile",
                "truncated": true
            }
        }
    }
}
```

## 使用方法

### 1. 作为HTTP服务

启动服务器：
```bash
cd backend
go run main.go
```

发送分析请求（带深度限制）：
```bash
curl -X POST http://localhost:8080/api/context-meta \
  -H "Content-Type: application/json" \
  -H "X-Max-Depth: 2" \
  -d '{
    "object_kind": "push",
    "project": {
      "git_http_url": "https://github.com/example/repo.git"
    },
    "ref": "refs/heads/main"
  }'
```

### 2. 使用演示脚本

```bash
# 使用默认深度（3层）
cd demo
go run context_analysis_demo.go /path/to/your/go/project

# 指定深度
go run context_analysis_demo.go /path/to/your/go/project 5
```

演示脚本会：
- 分析指定路径的Go项目
- 显示配置的深度和实际分析深度
- 输出结构化的分析结果
- 标识被截断的字段
- 生成详细的JSON报告文件
- 显示User结构体的字段树状图

### 3. 作为库使用

```go
import "git.in.zhihu.com/ad-engine/tower/backend/api"

// 使用默认深度
analyzer := api.NewCodeAnalyzer("/path/to/project")

// 指定深度
analyzer := api.NewCodeAnalyzerWithDepth("/path/to/project", 4)

// 分析User结构体上下文
contextMeta, err := analyzer.AnalyzeUserContext()
if err != nil {
    log.Fatal(err)
}

// 检查深度信息
fmt.Printf("配置深度: %d\n", contextMeta.MaxDepth)
fmt.Printf("实际深度: %d\n", contextMeta.ActualDepth)
```

## 深度控制的优势

### 1. 性能优化
- 限制分析深度可以显著减少分析时间
- 降低内存使用量
- 避免处理过深的嵌套结构

### 2. 数据大小控制
- 防止输出数据过大
- 减少网络传输量
- 便于客户端处理

### 3. 避免循环引用
- 防止无限递归
- 处理复杂的类型关系
- 保证分析过程的稳定性

### 4. 灵活性
- 根据具体需求调整深度
- 平衡分析完整性和性能
- 支持不同场景的使用

## 测试

运行单元测试：
```bash
cd backend/api
go test -v
```

测试覆盖了：
- GitLab webhook事件解析
- 代码仓库克隆
- AST分析功能
- 结构体字段提取
- 深度限制功能

## 技术特点

### AST深度分析
- 使用Go的`go/ast`、`go/parser`、`go/types`包
- 支持复杂的类型解析（指针、切片、映射、接口）
- 处理循环引用和递归结构
- **智能深度控制**，在指定深度处截断分析

### 依赖管理
- 自动下载和解析Go模块依赖
- 支持第三方包的类型分析
- 处理vendor目录和模块代理

### 错误处理
- 完善的错误处理和日志记录
- 临时目录自动清理
- 网络超时和重试机制

### 性能优化
- 缓存已分析的类型信息
- **可配置的递归深度限制**防止无限循环
- 并发安全的数据结构
- **内存使用优化**，避免分析过深结构

## 配置选项

可以通过环境变量配置：
- `ANALYSIS_MAX_DEPTH`: 分析最大深度（默认3，范围1-10）
- `CLONE_TIMEOUT`: Git克隆超时时间（默认300秒）
- `TEMP_DIR`: 临时目录路径（默认系统临时目录）

## 故障排除

### 常见问题

1. **分析结果不完整**
   - 检查是否因深度限制导致截断
   - 增加 `max_depth` 参数或配置
   - 查看响应中的 `truncated` 字段

2. **性能问题**
   - 降低分析深度以提高性能
   - 检查是否有过深的嵌套结构
   - 使用环境变量 `ANALYSIS_MAX_DEPTH=2`

3. **内存使用过高**
   - 设置较小的分析深度
   - 检查是否有循环引用
   - 监控 `actualDepth` 字段

4. **Git克隆失败**
   - 检查仓库URL是否正确
   - 确认网络连接和权限
   - 验证分支名是否存在

5. **依赖下载失败**
   - 检查Go模块代理设置
   - 确认go.mod文件格式正确
   - 验证网络连接

6. **AST解析错误**
   - 确认Go代码语法正确
   - 检查导入路径是否有效
   - 验证类型定义完整性

### 调试模式

启用详细日志：
```bash
export DEBUG=true
export ANALYSIS_MAX_DEPTH=2
go run main.go
```

### 深度优化建议

| 使用场景 | 推荐深度 | 说明 |
|---------|---------|------|
| 快速预览 | 1-2 | 仅显示顶层字段 |
| 一般分析 | 3-4 | 平衡完整性和性能 |
| 详细分析 | 5-7 | 深入分析嵌套结构 |
| 完整分析 | 8-10 | 最大程度的完整性 |

## 扩展开发

### 添加新的分析功能

1. 在`CodeAnalyzer`中添加新方法
2. 实现相应的AST遍历逻辑，考虑深度限制
3. 更新`ContextMetaInfo`结构体
4. 添加相应的测试用例
5. 考虑新功能对深度控制的影响

### 支持其他语言

系统架构支持扩展到其他编程语言：
1. 实现语言特定的分析器接口
2. 添加相应的依赖管理逻辑
3. 扩展数据结构以支持语言特性
4. 实现对应的深度控制机制

## 许可证

本项目采用内部许可证，仅供知乎内部使用。

## 贡献指南

1. Fork项目仓库
2. 创建功能分支
3. 提交代码变更
4. 创建Pull Request
5. 等待代码审查

## 联系方式

如有问题或建议，请联系开发团队。 