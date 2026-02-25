# 前端错误检查脚本 (PowerShell版本)

Write-Host "🔍 开始检查前端文件错误..." -ForegroundColor Green

# 检查HTML文件
Write-Host "`n📄 检查HTML文件语法..." -ForegroundColor Yellow
Get-ChildItem -Path "frontend" -Filter "*.html" | ForEach-Object {
    Write-Host "检查文件: $($_.Name)"
    # 简单的HTML标签匹配检查
    $content = Get-Content $_.FullName -Raw
    if ($content -match "<html.*?>.*</html>" -and $content -match "<head.*?>.*</head>" -and $content -match "<body.*?>.*</body>") {
        Write-Host "  ✓ HTML结构完整" -ForegroundColor Green
    } else {
        Write-Host "  ✗ HTML结构可能不完整" -ForegroundColor Red
    }
}

# 检查JavaScript常见问题
Write-Host "`n📜 检查JavaScript相关问题..." -ForegroundColor Yellow

# 检查未定义的函数调用
Write-Host "检查未定义的函数引用..."
$files = Get-ChildItem -Path "frontend" -Filter "*.html" -Recurse
foreach ($file in $files) {
    $content = Get-Content $file.FullName -Raw
    
    # 检查showSection调用但没有定义
    if ($content -match "showSection\(" -and $content -notmatch "function showSection") {
        Write-Host "  ⚠ 文件 $($file.Name) 中调用了 showSection 但可能未定义" -ForegroundColor Yellow
    }
    
    # 检查重复的函数定义
    $loginCount = ($content | Select-String -Pattern "function login\(").Length
    if ($loginCount -gt 1) {
        Write-Host "  ⚠ 文件 $($file.Name) 中发现重复的 login 函数定义 ($loginCount 次)" -ForegroundColor Yellow
    }
}

# 检查API路径
Write-Host "`n检查API路径配置..."
$files = Get-ChildItem -Path "frontend" -Filter "*.html" -Recurse
foreach ($file in $files) {
    $content = Get-Content $file.FullName -Raw
    $apiCalls = [regex]::Matches($content, "fetch\(['""](/api/[^'""]*)")
    if ($apiCalls.Count -gt 0) {
        Write-Host "文件 $($file.Name) 中的API调用:"
        foreach ($call in $apiCalls) {
            Write-Host "  - $($call.Groups[1].Value)" -ForegroundColor Cyan
        }
    }
}

Write-Host "`n✅ 前端错误检查完成" -ForegroundColor Green

Write-Host "`n🔧 建议的测试步骤:" -ForegroundColor Yellow
Write-Host "1. 访问 http://localhost:8080/static/test_fixed.html 进行功能测试" -ForegroundColor White
Write-Host "2. 打开浏览器开发者工具，检查Console中的错误信息" -ForegroundColor White
Write-Host "3. 验证以下API端点是否正常响应:" -ForegroundColor White
Write-Host "   - http://localhost:8080/health" -ForegroundColor Gray
Write-Host "   - http://localhost:8080/api/base/stations" -ForegroundColor Gray
Write-Host "   - http://localhost:8080/api/user/login" -ForegroundColor Gray
Write-Host "4. 测试用户注册和登录流程" -ForegroundColor White
Write-Host "5. 测试车票查询和购买流程" -ForegroundColor White

Write-Host "`n🚀 启动测试页面命令:" -ForegroundColor Yellow
Write-Host "Start-Process 'http://localhost:8080/static/test_fixed.html'" -ForegroundColor White