-- 简化版建表脚本
USE ticket_system;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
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

-- 车站表
CREATE TABLE IF NOT EXISTS stations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    city VARCHAR(50) NOT NULL,
    code VARCHAR(10) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 座位类型表
CREATE TABLE IF NOT EXISTS seat_types (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(20) NOT NULL UNIQUE,
    code VARCHAR(10) NOT NULL UNIQUE
);

-- 列车表
CREATE TABLE IF NOT EXISTS trains (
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

-- 列车座位库存表
CREATE TABLE IF NOT EXISTS train_seats (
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

-- 订单表
CREATE TABLE IF NOT EXISTS orders (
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

-- 插入基础数据
INSERT IGNORE INTO stations (name, city, code) VALUES 
('北京南站', '北京', 'BJN'),
('上海虹桥站', '上海', 'SHH'),
('广州南站', '广州', 'GZN'),
('深圳北站', '深圳', 'SZB'),
('杭州东站', '杭州', 'HZD');

INSERT IGNORE INTO seat_types (name, code) VALUES 
('商务座', 'SWZ'),
('一等座', 'ZY'),
('二等座', 'ZE');

INSERT IGNORE INTO trains (train_no, train_type, start_station_id, end_station_id, departure_time, arrival_time, duration) VALUES 
('G1', 'G', 1, 2, '09:00:00', '13:28:00', 268),
('G2', 'G', 2, 1, '10:00:00', '14:28:00', 268);

INSERT IGNORE INTO train_seats (train_id, seat_type_id, date, total_count, available_count, price) VALUES 
(1, 1, '2026-02-16', 10, 10, 1748.00),
(1, 2, '2026-02-16', 20, 20, 933.00),
(1, 3, '2026-02-16', 50, 50, 553.00),
(2, 1, '2026-02-16', 10, 10, 1748.00),
(2, 2, '2026-02-16', 20, 20, 933.00),
(2, 3, '2026-02-16', 50, 50, 553.00);