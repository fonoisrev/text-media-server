#!/bin/bash

# 初始化 Git 仓库
git init

# 添加所有文件
git add .

# 创建初始提交
git commit -m "Initial commit: text-media-server RTMP server"

# 显示状态
git status

echo ""
echo "Git 仓库已初始化并提交完成！"
echo ""
echo "接下来，请在 GitHub 上创建新仓库 'text-media-server'，然后运行："
echo "  git remote add origin https://github.com/YOUR_USERNAME/text-media-server.git"
echo "  git branch -M main"
echo "  git push -u origin main"
echo ""
echo "或者使用 SSH："
echo "  git remote add origin git@github.com:YOUR_USERNAME/text-media-server.git"
echo "  git branch -M main"
echo "  git push -u origin main"
