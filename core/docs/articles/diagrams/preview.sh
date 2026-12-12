#!/bin/bash
# 快速预览架构图

DIAGRAM_DIR="/Users/andredw/workspace/cognitive/cognitive-document/80-articles/diagrams"

echo "📊 Agent 与本体的契约 - 架构图预览"
echo "=========================================="
echo ""

# 检查文件是否存在
if [ ! -f "$DIAGRAM_DIR/agent-ontology-contract.gif" ]; then
    echo "❌ 错误：找不到架构图文件"
    exit 1
fi

# 显示文件信息
echo "📁 文件位置："
echo "   $DIAGRAM_DIR/"
echo ""

echo "📄 生成的文件："
ls -lh "$DIAGRAM_DIR"/*.{gif,png,excalidraw,json} 2>/dev/null | awk '{printf "   %s  %9s  %s\n", $9, $5, $6" "$7" "$8}'
echo ""

# GIF 信息
echo "🎬 动态 GIF 信息："
if command -v ffprobe &> /dev/null; then
    ffprobe -v error -select_streams v:0 -count_frames \
      -show_entries stream=width,height,r_frame_rate,nb_read_frames \
      -show_entries format=duration \
      -of default=noprint_wrappers=1 \
      "$DIAGRAM_DIR/agent-ontology-contract.gif" | while read line; do
        echo "   $line"
    done
else
    echo "   ⚠️  ffprobe 未安装，无法显示详细信息"
fi
echo ""

# PNG 信息
echo "🖼️  静态 PNG 信息："
if command -v sips &> /dev/null; then
    sips -g pixelWidth -g pixelHeight "$DIAGRAM_DIR/agent-ontology-contract.png" | grep -E "pixelWidth|pixelHeight" | sed 's/^/   /'
else
    echo "   ⚠️  sips 未安装，无法显示详细信息"
fi
echo ""

# 打开选项
echo "🚀 快速操作："
echo "   1. open \"$DIAGRAM_DIR/agent-ontology-contract.gif\"    # 预览动态图"
echo "   2. open \"$DIAGRAM_DIR/agent-ontology-contract.png\"    # 预览静态图"
echo "   3. open \"https://excalidraw.com\"                      # 编辑 Excalidraw"
echo "   4. open \"$DIAGRAM_DIR\"                                # 打开文件夹"
echo ""

# 询问是否打开
read -p "是否打开动态 GIF 预览？[y/N] " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    open "$DIAGRAM_DIR/agent-ontology-contract.gif"
    echo "✅ 已打开预览"
else
    echo "👋 跳过预览"
fi
