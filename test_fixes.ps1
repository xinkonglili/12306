# 测试修复后的登录和订单功能

Write-Host "🚀 开始测试修复后的功能..." -ForegroundColor Green

# 测试1: 登录功能
Write-Host "`n🧪 测试1: 用户登录功能" -ForegroundColor Yellow
try {
    $body = @{
        username = "testuser"
        password = "123456"
    } | ConvertTo-Json
    
    $loginResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/user/login" -Method POST -Body $body -ContentType "application/json"
    
    Write-Host "✅ 登录成功!" -ForegroundColor Green
    Write-Host "响应数据: $($loginResponse | ConvertTo-Json -Depth 3)"
} catch {
    Write-Host "❌ 登录测试失败: $($_.Exception.Message)" -ForegroundColor Red
}

# 测试2: 获取车站数据
Write-Host "`n🧪 测试2: 获取车站数据" -ForegroundColor Yellow
try {
    $stationsResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/base/stations" -Method GET
    Write-Host "✅ 车站数据获取成功!" -ForegroundColor Green
    Write-Host "车站数量: $($stationsResponse.data.Count)"
} catch {
    Write-Host "❌ 车站数据获取失败: $($_.Exception.Message)" -ForegroundColor Red
}

# 测试3: 订单查询（使用token 1）
Write-Host "`n🧪 测试3: 订单查询功能" -ForegroundColor Yellow
try {
    $headers = @{
        "Authorization" = "Bearer 1"
        "Content-Type" = "application/json"
    }
    $ordersResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/ticket/orders" -Method GET -Headers $headers
    Write-Host "✅ 订单查询成功!" -ForegroundColor Green
    Write-Host "订单数量: $($ordersResponse.data.list.Count)"
} catch {
    Write-Host "❌ 订单查询失败: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n🎉 所有测试完成!" -ForegroundColor Green
Write-Host "请在浏览器中访问 http://localhost:8080 进行手动测试" -ForegroundColor Cyan