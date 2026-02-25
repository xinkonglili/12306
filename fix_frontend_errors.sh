#!/bin/bash

echo "🔍 开始检查前端文件错误..."

# 检查HTML文件语法
echo "📄 检查HTML文件..."
find frontend -name "*.html" -exec echo "检查 {}" \; -exec xmllint --noout {} \; 2>&1 | grep -v "validity error" || echo "HTML文件语法检查完成"

# 检查JavaScript语法错误
echo "📜 检查JavaScript相关问题..."

# 检查常见的JavaScript错误模式
echo "检查未定义变量引用..."
grep -r "showSection(" frontend/ --include="*.html" | grep -v "function showSection"

echo "检查重复的函数定义..."
grep -r "function login()" frontend/ --include="*.html" | wc -l

echo "检查API路径问题..."
grep -r "/api/" frontend/ --include="*.html"

echo "✅ 前端错误检查完成"

echo ""
echo "🔧 建议的修复步骤:"
echo "1. 访问 http://localhost:8080/static/test_fixed.html 进行功能测试"
echo "2. 检查浏览器控制台的错误信息"
echo "3. 验证所有API端点是否正常响应"
echo "4. 测试用户注册和登录流程"