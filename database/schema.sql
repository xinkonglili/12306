-- 12306抢票系统数据库设计

CREATE DATABASE IF NOT EXISTS ticket_system DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE ticket_system;

-- 用户表
CREATE TABLE users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE COMMENT '用户名',
    password VARCHAR(255) NOT NULL COMMENT '密码',
    phone VARCHAR(20) NOT NULL UNIQUE COMMENT '手机号',
    email VARCHAR(100) COMMENT '邮箱',
    real_name VARCHAR(50) COMMENT '真实姓名',
    id_card VARCHAR(20) UNIQUE COMMENT '身份证号',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_username (username),
    INDEX idx_phone (phone)
) ENGINE=InnoDB COMMENT='用户表';

-- 车站表
CREATE TABLE stations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE COMMENT '车站名称',
    city VARCHAR(50) NOT NULL COMMENT '所在城市',
    code VARCHAR(10) NOT NULL UNIQUE COMMENT '车站代码',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_city (city)
) ENGINE=InnoDB COMMENT='车站表';

-- 列车表
CREATE TABLE trains (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    train_no VARCHAR(20) NOT NULL UNIQUE COMMENT '车次号',
    train_type ENUM('G', 'D', 'C', 'Z', 'T', 'K') NOT NULL COMMENT '列车类型',
    start_station_id INT NOT NULL COMMENT '始发站ID',
    end_station_id INT NOT NULL COMMENT '终点站ID',
    departure_time TIME NOT NULL COMMENT '发车时间',
    arrival_time TIME NOT NULL COMMENT '到达时间',
    duration INT NOT NULL COMMENT '运行时长(分钟)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (start_station_id) REFERENCES stations(id),
    FOREIGN KEY (end_station_id) REFERENCES stations(id),
    INDEX idx_train_no (train_no)
) ENGINE=InnoDB COMMENT='列车表';

-- 座位类型表
CREATE TABLE seat_types (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(20) NOT NULL UNIQUE COMMENT '座位类型名称',
    code VARCHAR(10) NOT NULL UNIQUE COMMENT '座位类型代码'
) ENGINE=InnoDB COMMENT='座位类型表';

-- 插入默认座位类型
INSERT INTO seat_types (name, code) VALUES 
('商务座', 'SWZ'),
('一等座', 'ZY'),
('二等座', 'ZE'),
('软卧', 'RW'),
('硬卧', 'YW'),
('软座', 'RZ'),
('硬座', 'YZ');

-- 列车座位库存表
CREATE TABLE train_seats (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    train_id BIGINT NOT NULL COMMENT '列车ID',
    seat_type_id INT NOT NULL COMMENT '座位类型ID',
    date DATE NOT NULL COMMENT '日期',
    total_count INT NOT NULL DEFAULT 0 COMMENT '总座位数',
    available_count INT NOT NULL DEFAULT 0 COMMENT '可用座位数',
    price DECIMAL(10,2) NOT NULL COMMENT '票价',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_train_seat_date (train_id, seat_type_id, date),
    FOREIGN KEY (train_id) REFERENCES trains(id),
    FOREIGN KEY (seat_type_id) REFERENCES seat_types(id),
    INDEX idx_date (date)
) ENGINE=InnoDB COMMENT='列车座位库存表';

-- 订单表
CREATE TABLE orders (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    order_no VARCHAR(50) NOT NULL UNIQUE COMMENT '订单号',
    user_id BIGINT NOT NULL COMMENT '用户ID',
    train_id BIGINT NOT NULL COMMENT '列车ID',
    seat_type_id INT NOT NULL COMMENT '座位类型ID',
    date DATE NOT NULL COMMENT '乘车日期',
    passenger_name VARCHAR(50) NOT NULL COMMENT '乘客姓名',
    passenger_id_card VARCHAR(20) NOT NULL COMMENT '乘客身份证',
    price DECIMAL(10,2) NOT NULL COMMENT '票价',
    status ENUM('pending', 'paid', 'cancelled', 'refunded') DEFAULT 'pending' COMMENT '订单状态',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (train_id) REFERENCES trains(id),
    FOREIGN KEY (seat_type_id) REFERENCES seat_types(id),
    INDEX idx_user_id (user_id),
    INDEX idx_order_no (order_no),
    INDEX idx_status (status)
) ENGINE=InnoDB COMMENT='订单表';

-- 初始化测试数据
-- 车站数据
INSERT INTO stations (name, city, code) VALUES 
('北京南站', '北京', 'BJN'),
('上海虹桥站', '上海', 'SHH'),
('广州南站', '广州', 'GZN'),
('深圳北站', '深圳', 'SZB'),
('杭州东站', '杭州', 'HZD');

-- 列车数据
INSERT INTO trains (train_no, train_type, start_station_id, end_station_id, departure_time, arrival_time, duration) VALUES 
('G1', 'G', 1, 2, '09:00:00', '13:28:00', 268),
('G2', 'G', 2, 1, '10:00:00', '14:28:00', 268),
('G3', 'G', 1, 3, '08:00:00', '12:30:00', 270);

-- 座位库存数据
INSERT INTO train_seats (train_id, seat_type_id, date, total_count, available_count, price) VALUES 
(1, 1, '2026-02-16', 10, 10, 1748.00),  -- G1 商务座
(1, 2, '2026-02-16', 20, 20, 933.00),   -- G1 一等座
(1, 3, '2026-02-16', 50, 50, 553.00),   -- G1 二等座
(2, 1, '2026-02-16', 10, 10, 1748.00),  -- G2 商务座
(2, 2, '2026-02-16', 20, 20, 933.00),   -- G2 一等座
(2, 3, '2026-02-16', 50, 50, 553.00);   -- G2 二等座