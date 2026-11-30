package main

import (
	"fmt"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type User7 struct {
	ID        int
	Name      string `gorm:"type:varchar(32);not null;unique"`
	CompanyID int
	Company   Company
}

type Company struct {
	ID   int
	Name string
}

var db7 *gorm.DB

func InitDB7() {
	// Data Source Name 的缩写，可以理解为数据库连接配置字符串
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`

	var err error
	db7, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		zap.L().Fatal("failed to connect database", zap.Error(err))
	}

	zap.L().Info("database connected")
}

func main() {
	// 初始化全局日志
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)
	defer logger.Sync()

	// 连接 MySQL 数据库
	InitDB7()

	// 创建表，自动迁移
	if err := db7.AutoMigrate(&User7{}, &Company{}); err != nil {
		zap.L().Fatal("migrate failed", zap.Error(err))
	}

	// 1. 查询用户，并预加载公司信息
	var users []User7
	if err := db7.Debug().Preload("Company").Find(&users).Error; err != nil {
		//SELECT * FROM `user7`
		zap.L().Fatal("failed to get users", zap.Error(err))
	}

	fmt.Println("查询已有用户：")
	for _, user := range users {
		fmt.Printf("%+v\n", user)
	}

	// 2. 先创建公司
	cmp := Company{
		Name: "字节",
	}

	if err := db7.Create(&cmp).Error; err != nil {
		zap.L().Fatal("failed to create company", zap.Error(err))
	}

	fmt.Printf("公司创建成功：%+v\n", cmp)
	//公司创建成功：{ID:1 Name:字节}

	// 3. 创建小王，指定 CompanyID
	newuser7 := User7{
		Name:      "小w",
		CompanyID: cmp.ID,
	}

	if err := db7.Create(&newuser7).Error; err != nil {
		zap.L().Fatal("failed to create user", zap.Error(err))
	}

	// 重新查询小王，并预加载公司信息
	//Preload("Company")：预加载公司信息。
	//First(&newuser7, newuser7.ID)：根据用户 ID 查询对应用户。
	//查询完成后，GORM 会将公司信息填充到 newuser7.Company 中。
	if err := db7.Preload("Company").First(&newuser7, newuser7.ID).Error; err != nil {
		zap.L().Fatal("failed to get user", zap.Error(err))
	}

	fmt.Printf("创建成功，newuser7: %+v\n", newuser7)
	//创建成功，newuser7: {ID:1 Name:小王 CompanyID:1 Company:{ID:1 Name:字节}}

	// 4. 创建小李，指定 CompanyID
	newuser71 := User7{
		Name:      "小l",
		CompanyID: cmp.ID,
	}

	if err := db7.Create(&newuser71).Error; err != nil {
		zap.L().Fatal("failed to create user", zap.Error(err))
	}

	// 重新查询小李，并预加载公司信息
	if err := db7.Preload("Company").First(&newuser71, newuser71.ID).Error; err != nil {
		zap.L().Fatal("failed to get user", zap.Error(err))
	}

	fmt.Printf("创建成功，newuser71: %+v\n", newuser71)
	//创建成功，newuser71: {ID:2 Name:小李 CompanyID:1 Company:{ID:1 Name:字节}}

	//查询已有用户：
	//{ID:1 Name:小王 CompanyID:1 Company:{ID:1 Name:字节}}
	//{ID:2 Name:小李 CompanyID:1 Company:{ID:1 Name:字节}}
	//公司创建成功：{ID:2 Name:字节}
	//创建成功，newuser7: {ID:3 Name:小w CompanyID:2 Company:{ID:2 Name:字节}}
	//创建成功，newuser71: {ID:4 Name:小l CompanyID:2 Company:{ID:2 Name:字节}}
}
