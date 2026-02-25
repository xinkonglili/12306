@echo off
echo 🔍 快速前端错误检查...

echo.
echo 📄 检查HTML文件基本结构...
findstr /C:"<html" frontend\*.html >nul
if %errorlevel% == 0 (
    echo ✓ 找到HTML标签
) else (
    echo ✗ 缺少HTML标签
)

findstr /C:"<head" frontend\*.html >nul
if %errorlevel% == 0 (
    echo ✓ 找到head标签
) else (
    echo ✗ 缺少head标签
)

findstr /C:"<body" frontend\*.html >nul
if %errorlevel% == 0 (
    echo ✓ 找到body标签
) else (
    echo ✗ 缺少body标签
)

echo.
echo 📜 检查JavaScript函数定义...
findstr /C:"function login" frontend\*.html | find /c /v "" 
echo 个login函数定义

findstr /C:"function showSection" frontend\*.html | find /c /v ""
echo 个showSection函数定义

echo.
echo 🔧 检查API调用...
findstr /C:"/api/" frontend\*.html
if %errorlevel% == 0 (
    echo ✓ 发现API调用
) else (
    echo ✗ 未发现API调用
)

echo.
echo ✅ 检查完成！
echo.
echo 建议测试步骤：
echo 1. 打开浏览器访问: http://localhost:8080/static/test_fixed.html
echo 2. 按F12打开开发者工具，查看Console错误
echo 3. 测试各个功能按钮是否正常工作

pause