# FileSearch v1.0.0 Release Notes

## 🎉 首次发布

FileSearch v1.0.0 是第一个正式版本，一个类似 Windows Everything 的 macOS 文件搜索工具。

## ✨ 主要特性

- ⚡ **极速搜索**: 基于内存索引，搜索响应 < 10ms
- 🔍 **多种搜索模式**: 支持精确匹配、前缀匹配、模糊匹配
- 📁 **实时索引更新**: 自动监控文件系统变化，增量更新索引
- 🎨 **现代化界面**: 原生 macOS 应用，美观易用
- ⌨️ **快捷键支持**: Cmd+K 快速聚焦搜索框
- 🖱️ **右键菜单**: 复制文件名、路径，在 Finder 中打开等
- 🚀 **高性能**: 使用 fastwalk 和 Trie 树优化
- 📊 **虚拟滚动**: 支持大量搜索结果流畅显示

## 🚀 快速开始

### 安装

1. 下载对应平台的压缩包
2. 解压文件
3. macOS: 将 `fileSearch.app` 拖拽到 Applications 文件夹
4. 首次运行如果提示安全警告，右键点击选择"打开"

### 使用

1. 启动应用后会自动索引用户主目录
2. 在搜索框输入文件名即可实时搜索
3. 使用方向键导航，Enter 打开文件
4. 右键点击结果可复制路径、在 Finder 中打开等

## 📋 系统要求

- macOS 10.13+ (High Sierra 或更高版本)
- 支持 Apple Silicon (M1/M2) 和 Intel 芯片

## 📝 已知问题

- 首次索引大量文件可能需要一些时间
- 未签名的应用会有安全警告（右键打开即可）

## 🔗 相关链接

- [GitHub 仓库](https://github.com/xxddccaa/fileSearch)
- [使用文档](README.md)
- [安装指南](INSTALL.md)
- [分发说明](DISTRIBUTION.md)

## 🙏 致谢

感谢使用 FileSearch！如有问题或建议，欢迎提交 Issue。
