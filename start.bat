@echo off
echo 正在启动12306抢票系统...
echo 请确保MySQL数据库已启动并创建了ticket_system数据库
echo 数据库脚本位置: database/schema.sql
echo.

go run main.go

pause