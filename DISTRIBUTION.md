# FileSearch 分发指南

本文档说明如何构建和分发 FileSearch 应用给其他用户使用。

## 📦 构建发布版本

### 方式 1: 使用 Makefile (推荐)

```bash
# 构建当前平台版本
make build

# 构建所有平台版本
make build-all
```

### 方式 2: 使用 Wails CLI

```bash
# 确保 wails 在 PATH 中
export PATH=$PATH:~/go/bin

# 构建当前平台
wails build

# 构建 macOS (Intel)
wails build -platform darwin/amd64

# 构建 macOS (Apple Silicon)
wails build -platform darwin/arm64

# 构建 Windows
wails build -platform windows/amd64

# 构建 Linux
wails build -platform linux/amd64
```

## 📁 构建输出位置

构建完成后，应用文件位于：

```
build/bin/
├── fileSearch.app          # macOS 应用包
├── fileSearch.exe          # Windows 可执行文件
└── fileSearch              # Linux 可执行文件
```

## 🍎 macOS 分发

### 方法 1: 直接分发 .app 文件

1. **构建应用**
   ```bash
   wails build -platform darwin/arm64  # Apple Silicon
   # 或
   wails build -platform darwin/amd64  # Intel
   ```

2. **压缩应用**
   ```bash
   cd build/bin
   zip -r fileSearch-macos.zip fileSearch.app
   ```

3. **分发方式**
   - 上传到网盘（百度网盘、Google Drive 等）
   - 上传到 GitHub Releases
   - 通过邮件发送

4. **用户使用**
   - 下载并解压 zip 文件
   - 双击 `fileSearch.app` 打开
   - 如果提示"无法打开，因为来自身份不明的开发者"，需要：
     - 右键点击应用 → 选择"打开"
     - 或在"系统偏好设置" → "安全性与隐私"中允许

### 方法 2: 创建 DMG 安装包（推荐）

1. **安装 create-dmg** (可选，用于创建 DMG)
   ```bash
   brew install create-dmg
   ```

2. **创建 DMG**
   ```bash
   cd build/bin
   create-dmg \
     --volname "FileSearch" \
     --window-pos 200 120 \
     --window-size 600 400 \
     --icon-size 100 \
     --icon "fileSearch.app" 150 200 \
     --hide-extension "fileSearch.app" \
     --app-drop-link 450 200 \
     "fileSearch.dmg" \
     "fileSearch.app"
   ```

3. **分发 DMG**
   - DMG 文件更专业，用户体验更好
   - 用户双击 DMG 后，将应用拖到 Applications 文件夹即可

### 方法 3: 代码签名（可选，用于正式发布）

如果需要避免"无法打开"的警告，可以申请 Apple 开发者账号并签名：

```bash
# 1. 申请 Apple Developer 账号 ($99/年)
# 2. 创建证书和配置文件
# 3. 签名应用
codesign --deep --force --verify --verbose --sign "Developer ID Application: Your Name" fileSearch.app

# 4. 验证签名
codesign --verify --verbose fileSearch.app
```

## 🪟 Windows 分发

1. **构建应用**
   ```bash
   wails build -platform windows/amd64
   ```

2. **分发方式**
   - 直接分发 `fileSearch.exe`
   - 或打包成 zip
   ```bash
   cd build/bin
   zip fileSearch-windows.zip fileSearch.exe
   ```

3. **用户使用**
   - 下载并解压
   - 双击 `fileSearch.exe` 运行
   - Windows Defender 可能会提示，需要用户选择"仍要运行"

## 🐧 Linux 分发

1. **构建应用**
   ```bash
   wails build -platform linux/amd64
   ```

2. **分发方式**
   - 直接分发可执行文件
   - 或打包成 tar.gz
   ```bash
   cd build/bin
   tar -czf fileSearch-linux.tar.gz fileSearch
   ```

3. **用户使用**
   ```bash
   # 解压
   tar -xzf fileSearch-linux.tar.gz
   
   # 添加执行权限
   chmod +x fileSearch
   
   # 运行
   ./fileSearch
   ```

## 🌐 GitHub Releases 分发（推荐）

这是最专业的分发方式：

### 1. 创建 Release

```bash
# 1. 构建所有平台版本
make build-all

# 2. 创建发布包
cd build/bin

# macOS
zip -r fileSearch-macos-arm64.zip fileSearch.app  # Apple Silicon
zip -r fileSearch-macos-amd64.zip fileSearch.app  # Intel

# Windows
zip fileSearch-windows-amd64.zip fileSearch.exe

# Linux
tar -czf fileSearch-linux-amd64.tar.gz fileSearch
```

### 2. 上传到 GitHub

1. 在 GitHub 仓库页面，点击 "Releases" → "Create a new release"
2. 填写版本号（如 `v1.0.0`）和发布说明
3. 上传所有平台的构建文件
4. 发布

### 3. 用户下载

用户可以从 GitHub Releases 页面下载对应平台的版本。

## 📋 分发清单

分发前请确保：

- [ ] 所有平台都已构建
- [ ] 测试过应用功能正常
- [ ] 创建了 README 或使用说明
- [ ] 版本号已更新
- [ ] 构建文件已压缩
- [ ] 已上传到分发平台（GitHub、网盘等）

## 🚀 快速分发脚本

创建一个自动化脚本：

```bash
#!/bin/bash
# build-release.sh

echo "Building FileSearch for all platforms..."

# 构建所有平台
wails build -platform darwin/arm64
wails build -platform darwin/amd64
wails build -platform windows/amd64
wails build -platform linux/amd64

# 创建发布目录
mkdir -p release
cd build/bin

# 打包 macOS
zip -r ../../release/fileSearch-macos-arm64.zip fileSearch.app
zip -r ../../release/fileSearch-macos-amd64.zip fileSearch.app

# 打包 Windows
zip ../../release/fileSearch-windows-amd64.zip fileSearch.exe

# 打包 Linux
tar -czf ../../release/fileSearch-linux-amd64.tar.gz fileSearch

echo "Build complete! Files are in the release/ directory."
```

使用方法：
```bash
chmod +x build-release.sh
./build-release.sh
```

## 📝 用户使用说明模板

创建 `USAGE.md` 供用户参考：

```markdown
# FileSearch 使用说明

## 安装

### macOS
1. 下载 `fileSearch-macos.zip`
2. 解压文件
3. 双击 `fileSearch.app` 打开
4. 如果提示安全警告，右键点击 → 选择"打开"

### Windows
1. 下载 `fileSearch-windows.zip`
2. 解压文件
3. 双击 `fileSearch.exe` 运行

### Linux
1. 下载 `fileSearch-linux.tar.gz`
2. 解压：`tar -xzf fileSearch-linux.tar.gz`
3. 添加执行权限：`chmod +x fileSearch`
4. 运行：`./fileSearch`

## 首次使用

1. 应用启动后会自动索引你的用户主目录
2. 等待索引完成（状态栏会显示进度）
3. 在搜索框输入文件名即可搜索

## 快捷键

- `Cmd+K` (macOS) / `Ctrl+K` (Windows/Linux): 聚焦搜索框
- `↑` / `↓`: 导航搜索结果
- `Enter`: 打开选中的文件
- `Esc`: 清空搜索

## 右键菜单

在搜索结果上右键点击可以：
- 复制文件名
- 复制路径
- 在 Finder/文件管理器 中打开

## 问题反馈

如遇问题，请访问：https://github.com/yourusername/fileSearch/issues
```

## 💡 其他分发方式

1. **Homebrew (macOS)**
   - 创建 Homebrew formula
   - 用户可以通过 `brew install` 安装

2. **Chocolatey (Windows)**
   - 创建 Chocolatey 包
   - 用户可以通过 `choco install` 安装

3. **Snap (Linux)**
   - 创建 Snap 包
   - 用户可以通过 `snap install` 安装

4. **直接邮件/网盘**
   - 最简单的方式
   - 适合小范围分发

## ⚠️ 注意事项

1. **文件大小**: Wails 应用通常较大（20-50MB），确保分发平台支持
2. **安全警告**: 未签名的应用会有安全警告，需要告知用户如何处理
3. **依赖**: 确保目标系统有必要的运行时（通常不需要额外依赖）
4. **版本管理**: 建议使用语义化版本号（如 v1.0.0）

## 📞 支持

如有问题，请查看：
- README.md - 项目说明
- GitHub Issues - 问题反馈
