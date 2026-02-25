# 12306抢票系统集成测试脚本

Write-Host "=== 12306抢票系统集成测试 ===" -ForegroundColor Green

# 测试1: 健康检查
Write-Host "`n1. 测试健康检查接口..." -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8080/health" -Method GET
    Write-Host "✓ 健康检查通过: $($response.StatusCode)" -ForegroundColor Green
} catch {
    Write-Host "✗ 健康检查失败: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

# 测试2: 获取车站列表
Write-Host "`n2. 测试获取车站列表..." -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8080/api/base/stations" -Method GET
    $data = $response.Content | ConvertFrom-Json
    if ($data.code -eq 0) {
        Write-Host "✓ 车站列表获取成功，共$($data.data.Count)个车站" -ForegroundColor Green
        $data.data | ForEach-Object { Write-Host "  - $($_.name) ($($_.city))" }
    } else {
        Write-Host "✗ 获取车站列表失败: $($data.message)" -ForegroundColor Red
    }
} catch {
    Write-Host "✗ 获取车站列表异常: $($_.Exception.Message)" -ForegroundColor Red
}

# 测试3: 用户注册
Write-Host "`n3. 测试用户注册..." -ForegroundColor Yellow
try {
    $registerData = @{
        username = "integration_test_" + (Get-Random -Maximum 10000)
        password = "123456"
        phone = "139" + (Get-Random -Minimum 10000000 -Maximum 99999999)
        real_name = "集成测试用户"
        id_card = "11010119900307" + (Get-Random -Minimum 1000 -Maximum 9999)
    } | ConvertTo-Json
    
    $response = Invoke-WebRequest -Uri "http://localhost:8080/api/user/register" -Method POST -ContentType "application/json" -Body $registerData
    $data = $response.Content | ConvertFrom-Json
    if ($data.code -eq 0) {
        Write-Host "✓ 用户注册成功: $($data.data.username)" -ForegroundColor Green
        $testUserId = $data.data.id
    } else {
        Write-Host "✗ 用户注册失败: $($data.message)" -ForegroundColor Red
    }
} catch {
    Write-Host "✗ 用户注册异常: $($_.Exception.Message)" -ForegroundColor Red
}

# 测试4: 用户登录
Write-Host "`n4. 测试用户登录..." -ForegroundColor Yellow
try {
    $loginData = @{
        username = "testuser"
        password = "123456"
    } | ConvertTo-Json
    
    $response = Invoke-WebRequest -Uri "http://localhost:8080/api/user/login" -Method POST -ContentType "application/json" -Body $loginData
    $data = $response.Content | ConvertFrom-Json
    if ($data.code -eq 0) {
        Write-Host "✓ 用户登录成功，获得token: $($data.data.token)" -ForegroundColor Green
        $token = $data.data.token
    } else {
        Write-Host "✗ 用户登录失败: $($data.message)" -ForegroundColor Red
    }
} catch {
    Write-Host "✗ 用户登录异常: $($_.Exception.Message)" -ForegroundColor Red
}

# 测试5: 获取用户信息
Write-Host "`n5. 测试获取用户信息..." -ForegroundColor Yellow
if ($token) {
    try {
        $headers = @{Authorization = "Bearer $token"}
        $response = Invoke-WebRequest -Uri "http://localhost:8080/api/user/info" -Method GET -Headers $headers
        $data = $response.Content | ConvertFrom-Json
        if ($data.code -eq 0) {
            Write-Host "✓ 用户信息获取成功:" -ForegroundColor Green
            Write-Host "  用户名: $($data.data.username)" -ForegroundColor Cyan
            Write-Host "  姓名: $($data.data.real_name)" -ForegroundColor Cyan
            Write-Host "  手机号: $($data.data.phone)" -ForegroundColor Cyan
        } else {
            Write-Host "✗ 获取用户信息失败: $($data.message)" -ForegroundColor Red
        }
    } catch {
        Write-Host "✗ 获取用户信息异常: $($_.Exception.Message)" -ForegroundColor Red
    }
}

# 测试6: 车票查询
Write-Host "`n6. 测试车票查询..." -ForegroundColor Yellow
try {
    $ticketData = @{
        fromStation = "1"
        toStation = "2" 
        travelDate = "2026-02-16"
    } | ConvertTo-Json
    
    $response = Invoke-WebRequest -Uri "http://localhost:8080/api/tickets" -Method POST -ContentType "application/json" -Body $ticketData
    $data = $response.Content | ConvertFrom-Json
    if ($data.code -eq 0) {
        Write-Host "✓ 车票查询成功，找到$($data.data.tickets.Count)趟列车" -ForegroundColor Green
        $data.data.tickets | ForEach-Object {
            Write-Host "  车次: $($_.trainNumber)" -ForegroundColor Cyan
            Write-Host "    出发: $($_.fromStation) -> 到达: $($_.toStation)" -ForegroundColor Cyan
            Write-Host "    时间: $($_.departureTime) -> $($_.arrivalTime)" -ForegroundColor Cyan
            Write-Host "    价格: 商务座¥$($_.businessSeatPrice) 一等座¥$($_.firstClassPrice) 二等座¥$($_.secondClassPrice)" -ForegroundColor Cyan
        }
    } else {
        Write-Host "✗ 车票查询失败: $($data.message)" -ForegroundColor Red
    }
} catch {
    Write-Host "✗ 车票查询异常: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n=== 测试完成 ===" -ForegroundColor Green
Write-Host "请在浏览器中访问 http://localhost:8080 进行手动测试" -ForegroundColor Yellow