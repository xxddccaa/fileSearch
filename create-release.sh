#!/bin/bash
# 创建 GitHub Release 的辅助脚本

REPO="xxddccaa/fileSearch"
VERSION="v1.0.0"
RELEASE_DIR="release"

echo "📦 Creating GitHub Release for $VERSION"
echo "=========================================="

# 检查是否有发布文件
if [ ! -d "$RELEASE_DIR" ] || [ -z "$(ls -A $RELEASE_DIR 2>/dev/null)" ]; then
    echo "❌ No release files found in $RELEASE_DIR/"
    echo "Please run 'make build' or './build-release.sh' first"
    exit 1
fi

echo ""
echo "Release files:"
ls -lh $RELEASE_DIR/

echo ""
echo "📝 To create the release:"
echo ""
echo "Option 1: Use GitHub Web UI (Recommended)"
echo "  1. Go to: https://github.com/$REPO/releases/new"
echo "  2. Tag: $VERSION"
echo "  3. Title: FileSearch $VERSION"
echo "  4. Description: (see RELEASE_NOTES.md)"
echo "  5. Upload files from $RELEASE_DIR/"
echo "  6. Click 'Publish release'"
echo ""
echo "Option 2: Use GitHub CLI (if installed)"
echo "  gh release create $VERSION \\"
echo "    --title 'FileSearch $VERSION' \\"
echo "    --notes-file RELEASE_NOTES.md \\"
echo "    $RELEASE_DIR/*"
echo ""
