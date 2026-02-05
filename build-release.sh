#!/bin/bash
# FileSearch Release Build Script
# 自动构建所有平台版本并打包

set -e

echo "🚀 FileSearch Release Build Script"
echo "===================================="

# 检查 wails 是否可用
if ! command -v wails &> /dev/null; then
    export PATH=$PATH:~/go/bin
    if ! command -v wails &> /dev/null; then
        echo "❌ Error: wails command not found"
        echo "Please install wails: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
        exit 1
    fi
fi

# 清理旧的构建
echo ""
echo "🧹 Cleaning old builds..."
rm -rf build/bin
rm -rf release
mkdir -p release

# 构建前端
echo ""
echo "📦 Building frontend..."
cd frontend
npm run build
cd ..

# 构建所有平台
echo ""
echo "🔨 Building for all platforms..."

echo "  → Building macOS (Apple Silicon)..."
wails build -platform darwin/arm64 -clean

echo "  → Building macOS (Intel)..."
wails build -platform darwin/amd64 -clean

echo "  → Building Windows..."
wails build -platform windows/amd64 -clean

echo "  → Building Linux..."
wails build -platform linux/amd64 -clean

# 打包
echo ""
echo "📦 Packaging release files..."

cd build/bin

# macOS Apple Silicon
if [ -d fileSearch.app ]; then
    zip -r ../../release/fileSearch-macos-arm64.zip fileSearch.app > /dev/null
    echo "  ✓ macOS (Apple Silicon) package created"
fi

# macOS Intel (需要重新构建，这里假设已经构建)
# 实际使用时需要分别构建

# Windows
if [ -f fileSearch.exe ]; then
    zip ../../release/fileSearch-windows-amd64.zip fileSearch.exe > /dev/null
    echo "  ✓ Windows package created"
fi

# Linux
if [ -f fileSearch ] && [ ! -d fileSearch.app ]; then
    tar -czf ../../release/fileSearch-linux-amd64.tar.gz fileSearch
    echo "  ✓ Linux package created"
fi

cd ../..

# 显示结果
echo ""
echo "✅ Build complete!"
echo ""
echo "Release files:"
ls -lh release/
echo ""
echo "📝 Next steps:"
echo "  1. Test the applications"
echo "  2. Upload to GitHub Releases or your distribution platform"
echo "  3. Update version number if needed"
echo ""
