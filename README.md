# 12306抢票系统

一个基于Go语言和Gin框架开发的简单火车票抢票系统。

## 功能特性

- ✅ 用户注册登录
- ✅ 车站信息查询
- ✅ 车票查询
- ✅ 并发抢票（带库存控制）
- ✅ 订单管理
- ✅ 订单取消

## 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL
- **配置管理**: Viper

### 前端
- **HTML/CSS/JavaScript**
- **原生JS** (无框架依赖)

## 项目结构

```
12306/
├── api/                  # API路由定义
├── config/               # 配置文件
├── controllers/          # 控制器层
├── database/             # 数据库相关
├── frontend/             # 前端页面
├── middleware/           # 中间件
├── models/               # 数据模型
├── services/             # 业务逻辑层
├── utils/                # 工具函数
├── .env                  # 环境变量配置
├── go.mod                # Go模块文件
├── main.go               # 程序入口
└── README.md             # 说明文档
```

## 快速开始

### 1. 环境准备

- Go 1.21+
- MySQL 5.7+
- Git

### 2. 数据库配置

```sql
-- 创建数据库
CREATE DATABASE ticket_system DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 执行数据库脚本
source database/schema.sql
```

### 3. 配置环境变量

修改 `.env` 文件中的数据库连接信息：

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=your_username
DB_PASSWORD=your_password
DB_NAME=ticket_system
```

### 4. 安装依赖

```bash
go mod tidy
```

### 5. 启动服务

```bash
go run main.go
```

服务将启动在 `http://localhost:8080`

## API接口文档

### 基础接口
- `GET /api/base/stations` - 获取所有车站
- `GET /api/base/seat-types` - 获取所有座位类型

### 用户接口
- `POST /api/user/register` - 用户注册
- `POST /api/user/login` - 用户登录
- `GET /api/user/info` - 获取用户信息

### 车票接口
- `POST /api/ticket/query` - 查询车票
- `POST /api/ticket/order` - 创建订单(抢票)
- `GET /api/ticket/orders` - 获取用户订单
- `DELETE /api/ticket/order/:id` - 取消订单

## 核心功能说明

### 抢票机制

系统采用数据库事务和行级锁来保证并发安全：

1. 查询座位库存
2. 检查余票数量
3. 使用事务更新库存
4. 创建订单记录
5. 提交事务

### 并发控制

```go
// 在ticket_service.go中
func (ts *TicketService) CreateOrder(userID uint, req *models.CreateOrderRequest) (*models.Order, error) {
    ts.lock.Lock()  // 简单互斥锁
    defer ts.lock.Unlock()
    
    tx := db.Begin()  // 数据库事务
    // ... 业务逻辑
    tx.Commit()
}
```

## 前端页面

访问 `http://localhost:8080` 即可使用Web界面：

- 首页：车票查询和抢票
- 登录注册：用户账户管理
- 我的订单：订单查看和管理

## 测试数据

系统初始化时会自动创建以下测试数据：

- 5个车站（北京南站、上海虹桥站等）
- 3趟列车（G1、G2、G3）
- 3种座位类型的价格和库存

## 注意事项

1. **并发安全**: 当前使用简单的互斥锁，在高并发场景下建议使用Redis分布式锁
2. **性能优化**: 可以添加Redis缓存热点数据
3. **安全性**: 生产环境需要加强：
   - 使用JWT替代简单token
   - 添加参数校验和防护
   - 实现限流和熔断机制
4. **监控告警**: 建议添加Prometheus监控和日志收集

## 扩展建议

- 添加支付功能
- 实现消息队列处理
- 增加验证码机制
- 添加座位选择功能
- 实现退票功能
- 添加管理员后台

## License

MIT