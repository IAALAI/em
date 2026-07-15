package database

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"em-server/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var UsersDB *gorm.DB
var ItemsDB *gorm.DB

func buildDSN(dbName string) string {
	host := os.Getenv("DB_HOST")
	portStr := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")

	if host == "" || portStr == "" || user == "" || password == "" {
		panic("missing database environment variables, please check .env file")
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		panic(fmt.Sprintf("invalid DB_PORT: %v", err))
	}

	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local&tls=true",
		user, password, host, port, dbName)
}

func Init() {
	// 关闭慢查询日志，避免远程数据库延迟干扰
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	// 先连接到默认库，创建 users 和 items 两个数据库
	log.Println("正在连接数据库...")
	adminDB, err := gorm.Open(mysql.Open(buildDSN("sys")), config)
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}

	log.Println("正在创建 users 和 items 数据库...")
	adminDB.Exec("CREATE DATABASE IF NOT EXISTS users")
	adminDB.Exec("CREATE DATABASE IF NOT EXISTS items")

	// 连接 users 库并建表
	log.Println("正在连接 users 库并建表...")
	UsersDB, err = gorm.Open(mysql.Open(buildDSN("users")), config)
	if err != nil {
		panic(fmt.Sprintf("failed to connect users database: %v", err))
	}
	UsersDB.AutoMigrate(&models.User{}, &models.Role{}, &models.OAuthGitHub{})

	// 初始化默认角色
	seedRoles(UsersDB)

	// 连接 items 库并建表
	log.Println("正在连接 items 库并建表...")
	ItemsDB, err = gorm.Open(mysql.Open(buildDSN("items")), config)
	if err != nil {
		panic(fmt.Sprintf("failed to connect items database: %v", err))
	}
	ItemsDB.AutoMigrate(&models.Item{}, &models.Score{})

	log.Println("数据库初始化完成")
}

// seedRoles 初始化三种默认角色
func seedRoles(db *gorm.DB) {
	roles := []models.Role{
		{ID: 1, Name: "normal", Description: "普通用户：可评分，评论仅自己可见", CanRate: true, CanCreateItem: false, CanPublishComment: false, CanManageUsers: false},
		{ID: 2, Name: "advanced", Description: "高级用户：可新增作品，可公开评论", CanRate: true, CanCreateItem: true, CanPublishComment: true, CanManageUsers: false},
		{ID: 3, Name: "admin", Description: "管理员：可配置用户权限", CanRate: true, CanCreateItem: true, CanPublishComment: true, CanManageUsers: true},
	}
	for _, role := range roles {
		db.FirstOrCreate(&models.Role{}, role)
	}
}
