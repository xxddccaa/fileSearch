# FileSearch macOS 安装指南

## 🚀 快速安装

### 方法 1: 拖拽安装（推荐）

1. **打开 Finder**
   - 按 `Cmd + Space` 打开 Spotlight
   - 输入 "Finder" 并回车

2. **打开 Applications 文件夹**
   - 在 Finder 侧边栏点击 "应用程序" (Applications)
   - 或按 `Cmd + Shift + A`

3. **拖拽应用**
   - 找到 `fileSearch.app` 文件
   - 将其拖拽到 Applications 文件夹

4. **运行应用**
   - 在 Applications 文件夹中双击 `fileSearch.app`
   - 或使用 Spotlight 搜索 "FileSearch" 并打开

### 方法 2: 使用终端命令

```bash
# 从构建目录复制到 Applications
# 请将 <项目路径> 替换为你的实际项目路径
cp -R <项目路径>/fileSearch/build/bin/fileSearch.app /Applications/

# 或者使用 mv 移动（如果不需要保留原文件）
mv <项目路径>/fileSearch/build/bin/fileSearch.app /Applications/
```

### 方法 3: 创建符号链接（开发时使用）

如果你还在开发，可以创建符号链接，这样更新后不需要重新安装：

```bash
# 创建符号链接
# 请将 <项目路径> 替换为你的实际项目路径
ln -s <项目路径>/fileSearch/build/bin/fileSearch.app /Applications/fileSearch.app
```

## ⚠️ 处理安全警告

首次运行时，macOS 可能会显示安全警告：

### 如果提示"无法打开，因为来自身份不明的开发者"

**解决方法 1: 右键打开（推荐）**
1. 在 Applications 文件夹中找到 `fileSearch.app`
2. **右键点击**应用
3. 选择 **"打开"**
4. 在弹出的对话框中点击 **"打开"**
5. 之后就可以正常双击打开了

**解决方法 2: 系统设置允许**
1. 打开 **"系统偏好设置"** (System Preferences)
2. 进入 **"安全性与隐私"** (Security & Privacy)
3. 在 **"通用"** (General) 标签页
4. 点击 **"仍要打开"** (Open Anyway) 按钮

**解决方法 3: 使用终端命令**
```bash
# 移除隔离属性
xattr -d com.apple.quarantine /Applications/fileSearch.app
```

## 🎯 添加到启动台

安装后，应用会自动出现在：
- **启动台** (Launchpad)
- **Spotlight** 搜索结果
- **应用程序** 文件夹

## 🔍 快速启动

安装后，你可以通过以下方式启动：

1. **Spotlight** (最快)
   - 按 `Cmd + Space`
   - 输入 "FileSearch"
   - 回车

2. **启动台**
   - 四指捏合触控板，或按 F4
   - 找到 FileSearch 图标
   - 点击

3. **Finder**
   - 打开 Applications 文件夹
   - 双击 FileSearch

4. **终端**
   ```bash
   open -a FileSearch
   ```

## 📌 创建 Dock 快捷方式

1. 启动应用
2. 应用图标会出现在 Dock 中
3. 右键点击 Dock 中的图标
4. 选择 **"选项"** → **"在 Dock 中保留"**

## 🗑️ 卸载

如果需要卸载应用：

```bash
# 删除应用
rm -rf /Applications/fileSearch.app

# 同时删除用户数据（可选）
rm -rf ~/.fileSearch
```

## 💡 提示

- 应用首次启动会自动索引你的用户主目录
- 可以在设置中更改索引目录
- 建议将常用目录添加到索引，而不是整个系统
