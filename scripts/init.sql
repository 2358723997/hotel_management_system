-- 创建数据库用户和权限
CREATE USER IF NOT EXISTS 'hotel_user'@'%' IDENTIFIED BY 'hotel_password';
GRANT ALL PRIVILEGES ON hotel_management.* TO 'hotel_user'@'%';
FLUSH PRIVILEGES;