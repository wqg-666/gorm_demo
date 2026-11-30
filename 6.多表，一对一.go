package main

import (
	"fmt"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type User6 struct {
	ID         int
	Name       string     `gorm:"type:varchar(32);not null;unique"`
	Age        int        `gorm:"type:int"`
	UserDetail UserDetail `gorm:"foreignKey:UserID"`
}

type UserDetail struct {
	ID      int
	UserID  int
	Address string `gorm:"type:varchar(128)"`
	Email   string `gorm:"type:varchar(128)"`
}

func InitDB6() {
	//Data Source Name 的缩写，可以理解为数据库连接配置字符串。
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`
	var err error
	db6, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		//Fatal(...)：记录严重错误日志，然后终止程序。
		zap.L().Fatal("failed to connect database", zap.Error(err))

	}
	//记录初始化成功日志
	zap.L().Info("database connected")
}

var db6 *gorm.DB

func main() {
	// 初始化全局日志，否则 zap.L() 是空实现，什么都不会输出
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)
	defer logger.Sync()
	//连接Mysql数据库
	InitDB6()
	//创建表 自动迁移，把结构体和数据表进行对应
	if err := db6.AutoMigrate(&User6{}, &UserDetail{}); err != nil {
		zap.L().Error("migrate failed", zap.Error(err))
	}
	//一对一，一个用户拥有一个详细信息
	user := User6{}
	if err := db6.Debug().Model(&User6{}).Preload("UserDetail").Find(&user).Error; err != nil {
		//SELECT * FROM `user6`
		zap.L().Fatal("failed to get user", zap.Error(err))
	}
	fmt.Printf("%+v\n", user)
	//{ID:0 Name: Age:0 UserDetail:{ID:0 UserID:0 Address: Email:}}

	//`Preload("UserDetail")` 重点！
	//Preload 就是预加载关联数据
	//如果不加 Preload：只会查 user6 表，`UserDetail` 是空结构体，不会去查 user_details。
	//加上 Preload：GORM 会自动额外发一条 SQL，根据用户 ID 去 user_details 表把对应的详情一起查出来，填充到 `user.UserDetail` 里面。

	newuser6 := User6{
		Name: "John Doe",
		Age:  24,
		//`newuser6` 里面内嵌了 UserDetail，这是 GORM HasOne 一对一的特性
		UserDetail: UserDetail{
			Address: "123 Main St",
			Email:   "john@doe.com",
		},
	}
	//`db6.Create(&newuser6)`：一次 Create，自动执行两次 insert
	//先插入 `user6` 表，生成用户 ID
	//自动把拿到的用户 ID 回填给 `UserDetail.UserID`，再插入 `user_details` 表
	if err := db6.Create(&newuser6).Error; err != nil {
		zap.L().Fatal("failed to create user", zap.Error(err))
	}
	fmt.Printf("创建成功，newuser6: %+v\n", newuser6)
	//创建成功，newuser: {ID:1 Name:John Doe Age:24 UserDetail:{ID:1 UserID:1 Address:123 Main St Email:john@doe.com}}

	//`UserDetail.UserID = 1` → 这是外键，不是自增，是 GORM 把 user6 刚生成的 ID 填进去做关联
}
