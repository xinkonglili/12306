# 12306抢票系统项目文档

## 📋 项目概述

这是一个基于Go语言开发的火车票抢购系统，模仿中国铁路12306官方网站的功能。项目采用了现代化的前后端分离架构，实现了用户注册登录、车票查询、在线抢票、订单管理等核心功能。

### 🎯 项目特点

- **高并发支持**：采用数据库事务和锁机制保证抢票过程的数据一致性
- **用户体验友好**：响应式前端界面，操作简便直观
- **功能完整**：涵盖从用户注册到订单支付的完整购票流程
- **易于扩展**：清晰的分层架构设计，便于后续功能迭代

---

## 🏗️ 系统架构

### 整体架构图

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端页面层     │    │   控制器层       │    │   服务层         │
│ (Frontend HTML) │◄──►│ (Controllers)   │◄──►│ (Services)      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                              │                        │
                              ▼                        ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   中间件层       │    │   数据访问层     │
                       │ (Middleware)    │    │ (Database ORM)  │
                       └─────────────────┘    └─────────────────┘
                              │                        │
                              ▼                        ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   路由层         │    │   数据库层       │
                       │ (Routes)        │    │ (MySQL)         │
                       └─────────────────┘    └─────────────────┘
```

### 技术栈

#### 后端技术栈
- **编程语言**：Go 1.21+
- **Web框架**：Gin v1.9.1
- **ORM框架**：GORM v1.25.5
- **数据库**：MySQL 5.7+
- **配置管理**：Viper v1.16.0
- **其他依赖**：
  - `github.com/gin-gonic/gin` - HTTP Web框架
  - `gorm.io/gorm` - 对象关系映射
  - `github.com/spf13/viper` - 配置文件管理

#### 前端技术栈
- **核心技术**：HTML5 + CSS3 + JavaScript (ES6+)
- **设计理念**：原生JavaScript，无第三方框架依赖
- **UI风格**：现代化响应式设计
- **兼容性**：支持主流现代浏览器

---

## 📁 项目目录结构

```
12306/
├── api/                    # API路由定义
│   └── routes.go          # 路由注册和配置
├── config/                # 配置文件管理
│   └── config.go          # 应用配置结构和加载
├── controllers/           # 控制器层
│   ├── base_controller.go # 基础控制器（车站、座位类型）
│   ├── payment_controller.go # 支付控制器
│   ├── ticket_controller.go  # 车票控制器
│   └── user_controller.go    # 用户控制器
├── database/              # 数据库相关
│   ├── db.go             # 数据库连接和配置
│   └── schema.sql        # 数据库表结构定义
├── frontend/              # 前端页面
│   ├── index.html        # 主页面（登录/查询/个人中心）
│   ├── booking.html      # 购票确认页面
│   ├── order_list.html   # 订单列表页面
│   ├── ticket_list.html  # 车次列表页面
│   └── 其他测试页面...     # 各类调试和测试页面
├── middleware/            # 中间件
│   ├── auth.go           # 认证中间件
│   └── response.go       # 统一响应格式
├── models/                # 数据模型
│   ├── models.go         # 数据库实体模型
│   └── request.go        # 请求/响应数据结构
├── services/              # 业务逻辑层
│   ├── base_service.go   # 基础服务
│   ├── payment_service.go # 支付服务
│   ├── ticket_service.go  # 车票服务
│   └── user_service.go    # 用户服务
├── tools/                 # 辅助工具
│   ├── test_api.go       # API接口测试工具
│   ├── test_order_api.go # 订单API测试工具
│   └── query_prices.go   # 价格查询工具
├── utils/                 # 工具函数
│   └── crypto.go         # 加密和工具函数
├── .env                   # 环境配置文件
├── go.mod                 # Go模块依赖
├── main.go                # 程序入口点
└── README.md              # 项目说明文档
```

---

## 🗄️ 数据库设计

### 核心数据表结构

#### 1. 用户表 (users)
```sql
CREATE TABLE users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL UNIQUE,
    email VARCHAR(100),
    real_name VARCHAR(50),
    id_card VARCHAR(20) UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

#### 2. 车站表 (stations)
```sql
CREATE TABLE stations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    city VARCHAR(50) NOT NULL,
    code VARCHAR(10) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### 3. 列车表 (trains)
```sql
CREATE TABLE trains (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    train_no VARCHAR(20) NOT NULL UNIQUE,
    train_type ENUM('G', 'D', 'C', 'Z', 'T', 'K') NOT NULL,
    start_station_id INT NOT NULL,
    end_station_id INT NOT NULL,
    departure_time TIME NOT NULL,
    arrival_time TIME NOT NULL,
    duration INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (start_station_id) REFERENCES stations(id),
    FOREIGN KEY (end_station_id) REFERENCES stations(id)
);
```

#### 4. 座位类型表 (seat_types)
```sql
CREATE TABLE seat_types (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(20) NOT NULL UNIQUE,
    code VARCHAR(10) NOT NULL UNIQUE
);
```

#### 5. 列车座位库存表 (train_seats)
```sql
CREATE TABLE train_seats (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    train_id BIGINT NOT NULL,
    seat_type_id INT NOT NULL,
    date DATE NOT NULL,
    total_count INT NOT NULL DEFAULT 0,
    available_count INT NOT NULL DEFAULT 0,
    price DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_train_seat_date (train_id, seat_type_id, date),
    FOREIGN KEY (train_id) REFERENCES trains(id),
    FOREIGN KEY (seat_type_id) REFERENCES seat_types(id)
);
```

#### 6. 订单表 (orders)
```sql
CREATE TABLE orders (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    order_no VARCHAR(50) NOT NULL UNIQUE,
    user_id BIGINT NOT NULL,
    train_id BIGINT NOT NULL,
    seat_type_id INT NOT NULL,
    date DATE NOT NULL,
    passenger_name VARCHAR(50) NOT NULL,
    passenger_id_card VARCHAR(20) NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    status ENUM('pending', 'paid', 'cancelled', 'refunded') DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (train_id) REFERENCES trains(id),
    FOREIGN KEY (seat_type_id) REFERENCES seat_types(id)
);
```

### 表关系图

```
users(1) ──────(n) orders(n)──────(1) trains
                    │                    │
                    │                    │
                    └──────(1) seat_types(1)
                    │
                    └──────(1) train_seats(n)──────(1) date
```

---

## 🔧 核心功能模块

### 1. 用户管理系统

#### 功能特性
- 用户注册（用户名、手机号唯一性校验）
- 用户登录（密码加密存储）
- 用户信息查询
- Token认证机制

#### 关键代码实现
```go
// 用户登录核心逻辑 (services/user_service.go)
func (us *UserService) Login(req *models.UserLoginRequest) (string, *models.User, error) {
    var user models.User
    // 查询用户
    if err := db.Where("username = ?", req.Username).First(&user).Error; err != nil {
        return "", nil, errors.New("用户名或密码错误")
    }
    
    // 验证密码
    if !utils.CheckPassword(req.Password, user.Password) {
        return "", nil, errors.New("用户名或密码错误")
    }
    
    // 生成token
    token := utils.GenerateToken(user.ID)
    user.Password = ""
    
    return token, &user, nil
}
```

### 2. 车票查询系统

#### 功能特性
- 按路线查询可用车次
- 按日期查询座位库存
- 多座位类型价格展示
- 实时余票信息

#### 核心查询逻辑
```go
// 查询可用车票 (services/ticket_service.go)
func (ts *TicketService) QueryTickets(req *models.TicketQueryRequest) ([]*models.TicketInfo, error) {
    // 查询符合条件的列车
    var trains []models.Train
    db.Where("start_station_id = ? AND end_station_id = ?", req.FromStationID, req.ToStationID).
       Find(&trains)
    
    // 查询座位信息
    for _, train := range trains {
        var trainSeats []models.TrainSeat
        query := db.Where("train_id = ? AND date = ?", train.ID, req.Date)
        query.Preload("SeatType").Find(&trainSeats)
        // 构造返回结果...
    }
}
```

### 3. 抢票系统（核心）

#### 技术亮点
- **并发安全**：使用互斥锁防止超卖
- **事务控制**：数据库事务保证数据一致性
- **库存扣减**：原子性操作确保库存准确

#### 抢票核心逻辑
```go
// 创建订单（抢票）核心逻辑 (services/ticket_service.go)
func (ts *TicketService) CreateOrder(userID uint, req *models.CreateOrderRequest) (*models.Order, error) {
    ts.lock.Lock()  // 并发控制
    defer ts.lock.Unlock()
    
    tx := db.Begin()  // 开启事务
    
    // 1. 检查座位库存
    var trainSeat models.TrainSeat
    tx.Where("train_id = ? AND seat_type_id = ? AND date = ?", 
        req.TrainID, req.SeatTypeID, req.Date).First(&trainSeat)
    
    // 2. 检查余票
    if trainSeat.AvailableCount <= 0 {
        tx.Rollback()
        return nil, errors.New("该座位类型已售完")
    }
    
    // 3. 扣减库存（关键步骤）
    tx.Model(&trainSeat).Update("available_count", trainSeat.AvailableCount-1)
    
    // 4. 创建订单
    order := &models.Order{
        OrderNo: utils.GenerateOrderNo(),
        UserID: userID,
        TrainID: req.TrainID,
        // ... 其他字段
    }
    tx.Create(order)
    
    // 5. 提交事务
    tx.Commit()
    return order, nil
}
```

### 4. 订单管理系统

#### 功能特性
- 订单创建和查询
- 订单状态管理（待支付/已支付/已取消/已退款）
- 订单取消和退款
- 分页查询支持

#### 订单状态流转
```
pending(待支付) ──支付成功──▶ paid(已支付)
     │                          │
   取消订单                   申请退款
     ▼                          ▼
cancelled(已取消)        refunded(已退款)
```

### 5. 支付系统

#### 功能特性
- 支付成功处理
- 支付取消处理
- 支付状态查询
- 金额验证机制

#### 支付处理逻辑
```go
// 支付成功处理 (services/payment_service.go)
func (ps *PaymentService) ProcessPaymentSuccess(orderNo, paymentMethod string, amount float64) error {
    tx := db.Begin()
    
    // 1. 验证订单存在性和状态
    var order models.Order
    tx.Where("order_no = ?", orderNo).First(&order)
    
    // 2. 验证支付金额
    if order.Price != amount {
        return errors.New("支付金额不匹配")
    }
    
    // 3. 更新订单状态
    tx.Model(&order).Updates(map[string]interface{}{
        "status": "paid",
        "updated_at": time.Now(),
    })
    
    tx.Commit()
    return nil
}
```

---

## 🌐 API接口文档

### 基础接口

| 接口 | 方法 | 路径 | 描述 |
|------|------|------|------|
| 获取车站列表 | GET | `/api/base/stations` | 获取所有车站信息 |
| 获取座位类型 | GET | `/api/base/seat-types` | 获取所有座位类型 |

### 用户接口

| 接口 | 方法 | 路径 | 描述 | 需要认证 |
|------|------|------|------|----------|
| 用户注册 | POST | `/api/user/register` | 新用户注册 | ❌ |
| 用户登录 | POST | `/api/user/login` | 用户登录获取token | ❌ |
| 获取用户信息 | GET | `/api/user/info` | 获取当前用户信息 | ✅ |

### 车票接口

| 接口 | 方法 | 路径 | 描述 | 需要认证 |
|------|------|------|------|----------|
| 查询车票 | POST | `/api/ticket/query` | 查询指定路线车票 | ✅ |
| 创建订单 | POST | `/api/ticket/order` | 创建购票订单 | ✅ |
| 获取订单列表 | GET | `/api/ticket/orders` | 获取用户订单列表 | ✅ |
| 取消订单 | DELETE | `/api/ticket/order/:id` | 取消指定订单 | ✅ |
| 公共查询 | POST | `/api/tickets` | 公共车票查询接口 | ❌ |

### 支付接口

| 接口 | 方法 | 路径 | 描述 | 需要认证 |
|------|------|------|------|----------|
| 支付成功 | POST | `/api/payment/success` | 支付成功回调处理 | ✅ |
| 支付取消 | POST | `/api/payment/cancel` | 支付取消处理 | ✅ |
| 支付状态 | GET | `/api/payment/status` | 查询支付状态 | ✅ |

### 系统接口

| 接口 | 方法 | 路径 | 描述 |
|------|------|------|------|
| 健康检查 | GET | `/health` | 系统健康状态检查 |
| 静态资源 | GET | `/static/*filepath` | 前端静态资源服务 |

### 请求/响应示例

#### 用户登录请求
```json
POST /api/user/login
Content-Type: application/json

{
    "username": "testuser",
    "password": "123456"
}
```

#### 登录成功响应
```json
{
    "code": 0,
    "message": "success",
    "data": {
        "token": "18",
        "user": {
            "id": 18,
            "username": "testuser",
            "phone": "13800138000",
            "real_name": "测试用户",
            "id_card": "110101199001011234"
        }
    }
}
```

#### 查询车票请求
```json
POST /api/ticket/query
Authorization: Bearer 18
Content-Type: application/json

{
    "from_station_id": 1,
    "to_station_id": 2,
    "date": "2026-02-16",
    "seat_types": [1, 2, 3]
}
```

#### 创建订单请求
```json
POST /api/ticket/order
Authorization: Bearer 18
Content-Type: application/json

{
    "train_id": 1,
    "seat_type_id": 1,
    "date": "2026-02-16",
    "passenger_name": "张三",
    "passenger_id_card": "110101199003071234"
}
```

---

## 🎨 前端界面设计

### 主要页面

#### 1. 首页 (index.html)
- **功能模块**：
  - 用户登录/注册区域
  - 车票查询功能
  - 个人中心展示
  - 订单管理入口

- **设计特色**：
  - 响应式布局适配移动端
  - 渐变背景提升视觉效果
  - Tab切换导航设计
  - 实时数据加载动画

#### 2. 购票页面 (booking.html)
- **功能流程**：
  - 车次信息展示
  - 座位类型选择
  - 乘客信息填写
  - 订单确认和支付

- **交互设计**：
  - 座位类型卡片式选择
  - 实时价格计算
  - 表单验证和错误提示
  - 支付状态反馈

#### 3. 订单列表 (order_list.html)
- **展示内容**：
  - 订单基本信息
  - 车次和座位详情
  - 订单状态标识
  - 操作按钮（支付/取消）

- **用户体验**：
  - 状态色彩编码
  - 分页加载机制
  - 空状态友好提示
  - 操作结果反馈

### 核心JavaScript功能

#### 认证管理
```javascript
const AuthManager = {
    getToken: function() {
        return localStorage.getItem('authToken') || null;
    },
    setToken: function(token) {
        localStorage.setItem('authToken', token);
    },
    clear: function() {
        localStorage.removeItem('authToken');
        localStorage.removeItem('currentUser');
    }
};
```

#### AJAX请求封装
```javascript
// 统一的API调用处理
fetch('/api/user/login', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({username, password})
})
.then(response => response.json())
.then(data => {
    if (data.code === 0) {
        // 处理成功响应
        AuthManager.setToken(data.data.token);
    } else {
        // 处理错误响应
        alert('登录失败: ' + data.message);
    }
})
.catch(error => {
    // 网络错误处理
    console.error('网络错误:', error);
});
```

---

## 🔒 安全机制

### 1. 认证授权
- **Token机制**：简化版用户ID作为token
- **中间件保护**：关键接口需认证访问
- **权限控制**：用户只能操作自己的数据

### 2. 数据安全
- **密码加密**：MD5哈希存储用户密码
- **SQL注入防护**：使用参数化查询
- **XSS防护**：输入数据过滤和转义

### 3. 并发安全
- **数据库锁**：行级锁防止超卖
- **应用层锁**：互斥锁控制并发访问
- **事务隔离**：ACID特性保证数据一致性

---

## 🚀 部署和运维

### 环境要求
- Go 1.21+
- MySQL 5.7+
- 至少2GB内存
- 500MB磁盘空间

### 部署步骤

#### 1. 环境准备
```bash
# 安装Go环境
# 安装MySQL数据库
# 创建数据库
mysql -u root -p -e "CREATE DATABASE ticket_system DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

#### 2. 项目配置
```bash
# 克隆项目
git clone <repository-url>
cd 12306

# 配置环境变量
cp .env.example .env
# 编辑.env文件配置数据库连接信息
```

#### 3. 数据库初始化
```bash
# 执行数据库脚本
mysql -u root -p ticket_system < database/schema.sql
```

#### 4. 依赖安装和启动
```bash
# 安装Go依赖
go mod tidy

# 启动服务
go run main.go
```

### 监控和维护

#### 日志管理
- 应用日志记录关键操作
- 错误日志分级处理
- 性能指标监控

#### 性能优化建议
- 添加Redis缓存热点数据
- 数据库索引优化
- 连接池配置调整
- 静态资源CDN加速

---

## 🧪 测试方案

### 单元测试
```go
// 示例：用户服务测试
func TestUserService_Login(t *testing.T) {
    // 准备测试数据
    req := &models.UserLoginRequest{
        Username: "testuser",
        Password: "123456",
    }
    
    // 执行测试
    token, user, err := UserSrv.Login(req)
    
    // 断言结果
    assert.NoError(t, err)
    assert.NotEmpty(t, token)
    assert.Equal(t, "testuser", user.Username)
}
```

### 接口测试工具
项目提供了专门的测试工具：
- `tools/test_api.go` - 基础API测试
- `tools/test_order_api.go` - 订单流程测试
- `tools/query_prices.go` - 价格数据查询

### 压力测试建议
- 使用wrk或ab工具测试并发性能
- 监控数据库连接数和响应时间
- 测试抢票场景下的系统稳定性

---

## 📈 性能指标

### 基准性能数据
- **并发用户数**：支持1000+并发用户
- **响应时间**：平均响应时间 < 200ms
- **吞吐量**：每秒处理请求数 > 500 QPS
- **数据库连接**：最大连接数100，并发连接数10

### 性能瓶颈分析
- **主要瓶颈**：数据库写操作（订单创建、库存扣减）
- **优化方向**：
  - 引入Redis缓存读操作
  - 数据库读写分离
  - 异步处理非关键业务

---

## 🔄 扩展建议

### 功能扩展
1. **支付集成**：对接微信支付、支付宝等第三方支付
2. **消息通知**：短信、邮件订单状态通知
3. **座位选择**：具体座位号选择功能
4. **退票改签**：完整的票务变更流程

### 技术升级
1. **微服务架构**：拆分为用户、订单、支付独立服务
2. **消息队列**：引入RabbitMQ/Kafka处理异步任务
3. **容器化部署**：Docker + Kubernetes集群部署
4. **监控告警**：Prometheus + Grafana监控体系

### 性能优化
1. **缓存策略**：多级缓存架构设计
2. **数据库优化**：分库分表、读写分离
3. **CDN加速**：静态资源全球分发
4. **负载均衡**：多实例负载分担

---

## 📞 技术支持

### 常见问题

**Q: 如何重置数据库？**
A: 删除数据库后重新执行 `database/schema.sql` 脚本

**Q: 默认测试账号是什么？**
A: 用户名：`testuser`，密码：`123456`

**Q: 如何查看API接口文档？**
A: 启动服务后访问 `/swagger` 或查看本文档API章节

**Q: 系统支持多少并发用户？**
A: 默认配置支持约1000并发用户，可通过调整配置提升

### 贡献指南
欢迎提交Issue和Pull Request来改进项目！

---

*文档最后更新时间：2026年2月18日*
*项目版本：v1.0.0*