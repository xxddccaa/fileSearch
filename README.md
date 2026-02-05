# FileSearch - macOS 极速文件搜索工具

一个类似 Windows Everything 的 macOS 文件搜索工具，使用 Go + Wails 构建的原生应用。

## ✨ 特性

- ⚡ **极速搜索**: 基于内存索引，搜索响应 < 10ms
- 🔍 **多种搜索模式**: 支持精确匹配、前缀匹配、模糊匹配
- 📁 **实时索引更新**: 自动监控文件系统变化，增量更新索引
- 🎨 **现代化界面**: 原生 macOS 应用，美观易用
- ⌨️ **快捷键支持**: Cmd+K 快速聚焦搜索框
- 🚀 **高性能**: 使用 fastwalk 和 Trie 树优化

## 🚀 快速开始

### 环境要求

- Go 1.23+
- Node.js 16+
- npm 或 yarn
- Wails CLI (安装: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`)

### 安装依赖

```bash
# 安装 Go 依赖
go mod download

# 安装前端依赖
cd frontend && npm install && cd ..
```

### 开发模式运行

```bash
# 方式1: 使用 Makefile (推荐)
make dev

# 方式2: 直接使用 wails
export PATH=$PATH:~/go/bin
wails dev
```

开发模式会：
- 自动编译 Go 代码
- 启动前端开发服务器
- 打开应用窗口
- 支持热重载

### 构建应用

```bash
# 方式1: 使用 Makefile
make build

# 方式2: 直接使用 wails
export PATH=$PATH:~/go/bin
wails build
```

构建完成后，应用会在 `build/bin/` 目录下：
- macOS: `fileSearch.app` (双击即可打开)
- Windows: `fileSearch.exe`
- Linux: `fileSearch`

### 打开应用

**开发模式**：
- 运行 `make dev` 或 `wails dev` 后会自动打开窗口

**构建后的应用**：
- macOS: 双击 `build/bin/fileSearch.app` 或在终端运行 `open build/bin/fileSearch.app`
- Windows: 双击 `build/bin/fileSearch.exe`
- Linux: 运行 `./build/bin/fileSearch`

### 使用

1. 首次启动会自动索引用户主目录
2. 在搜索框输入文件名进行搜索
3. 使用方向键导航结果
4. 按 Enter 打开文件/文件夹
5. 点击设置按钮配置索引目录

## 🏗️ 技术架构

- **后端**: Go 1.23+
- **前端**: TypeScript + Vite
- **框架**: Wails v2
- **索引**: 内存索引 + Trie 树
- **文件监控**: fsnotify
- **文件扫描**: fastwalk

## 📦 项目结构

```
fileSearch/
├── app.go                 # Wails 应用入口
├── main.go                # 主程序
├── internal/
│   ├── indexer/          # 索引引擎
│   │   ├── index.go      # 索引数据结构
│   │   ├── trie.go       # Trie 树实现
│   │   ├── builder.go   # 索引构建
│   │   └── searcher.go   # 搜索逻辑
│   └── watcher/          # 文件系统监控
│       └── watcher.go    # 增量更新
├── frontend/             # 前端代码
│   └── src/
│       ├── main.ts       # 主入口
│       └── app.css       # 样式
└── build/                # 构建配置
```

## 🎯 核心功能

### 索引系统

- 使用 fastwalk 快速扫描目录
- 内存索引 + Trie 树双重索引
- 支持排除目录配置
- 自动跳过隐藏文件

### 搜索引擎

- **精确匹配**: O(1) 直接查找
- **前缀匹配**: Trie 树 O(m) 查找
- **模糊匹配**: 字符串包含匹配 + 评分排序

### 文件监控

- 实时监控文件系统变化
- 自动增量更新索引
- 处理文件创建/删除/重命名事件

## ⌨️ 快捷键

- `Cmd+K` / `Ctrl+K`: 聚焦搜索框
- `↑` / `↓`: 导航搜索结果
- `Enter`: 打开选中的文件/文件夹
- `Esc`: 清空搜索、关闭设置面板或隐藏右键菜单

## 🖱️ 右键菜单

在搜索结果上右键点击，可以：

- **📂 Open**: 打开文件/文件夹
- **📁 Open in Finder**: 在 Finder 中打开所在文件夹
- **📋 Copy Name**: 复制文件名
- **📋 Copy Path**: 复制完整路径
- **📋 Copy Directory**: 复制所在目录路径
- **👁️ Reveal in Finder**: 在 Finder 中显示并选中文件

## 🔧 配置

在设置面板中可以：
- 设置索引目录
- 重新构建索引
- 查看索引状态

## 💡 创意功能建议

以下是一些可以增强 FileSearch 的创意功能：

### 已实现
- ✅ 实时搜索（输入即显示）
- ✅ 右键菜单（复制、打开等）
- ✅ 虚拟滚动（处理大量结果）
- ✅ 模糊匹配和智能排序

### 可添加的功能

1. **搜索历史**
   - 记录最近搜索的关键词
   - 快速重新搜索历史记录

2. **收藏/书签**
   - 收藏常用文件/文件夹
   - 快速访问收藏项

3. **文件预览**
   - 悬停显示文件预览（图片、文本等）
   - 快速预览文件内容

4. **高级搜索语法**
   - `type:pdf` 按类型搜索
   - `size:>10MB` 按大小搜索
   - `modified:today` 按修改时间搜索
   - `path:/Users/name/projects` 限制搜索路径

5. **标签系统**
   - 给文件添加标签
   - 按标签搜索和过滤

6. **搜索建议**
   - 输入时显示搜索建议
   - 基于历史搜索的智能提示

7. **多选操作**
   - 支持多选文件
   - 批量操作（复制、移动、删除）

8. **文件操作**
   - 重命名文件
   - 删除文件（带确认）
   - 移动到其他位置

9. **主题切换**
   - 深色/浅色主题
   - 自定义颜色方案

10. **全局快捷键**
    - 系统级快捷键（如 Cmd+Space）
    - 快速启动搜索窗口

11. **文件内容搜索**
    - 搜索文件内容（文本文件）
    - 高亮匹配内容

12. **统计信息**
    - 显示文件数量、大小统计
    - 索引构建进度详情

## 📝 开发计划

- [x] 基础索引和搜索
- [x] 文件系统监控
- [x] 现代化 UI
- [x] 右键菜单
- [x] 虚拟滚动
- [ ] 文件内容搜索
- [ ] 搜索历史
- [ ] 全局快捷键
- [ ] 文件预览
- [ ] 高级搜索语法

## 📦 分发应用

### 快速分发

```bash
# 构建所有平台并打包
make release

# 或使用脚本
./build-release.sh
```

构建完成后，发布文件在 `release/` 目录下。

### 分发方式

1. **GitHub Releases** (推荐)
   - 上传到 GitHub Releases 页面
   - 用户可以从 Releases 下载

2. **直接分发**
   - 压缩文件可以直接发送给用户
   - macOS: `.zip` 文件
   - Windows: `.zip` 文件
   - Linux: `.tar.gz` 文件

3. **网盘/邮件**
   - 上传到网盘分享链接
   - 或通过邮件发送

详细的分发说明请查看 [DISTRIBUTION.md](DISTRIBUTION.md)

## 📄 License

MIT License
