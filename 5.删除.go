package main

import (
	"go.uber.org/zap" //这是一个第三方日志库，常用于记录程序运行过程中的信息、警告和错误。
	// L()：获取全局 Logger。
	//zap.L().Info("数据库连接成功")*9
	//zap.L().Error("数据库连接失败")
	"gorm.io/driver/mysql" //GORM 的 MySQL 驱动,让 GORM 能够使用 MySQL 数据库。
	"gorm.io/gorm"         //在底层数据库接口之上提供更方便的 ORM 操作。GORM 核心库，负责 ORM、查询、增删改查、迁移等
)

var db5 *gorm.DB //gorm.DB：GORM提供的数据库操作类型。*gorm.DB：指向 gorm.DB 对象的指针

// 默认字段名为ID的作为主键
// `gorm:"primary_key"`

type User5 struct {
	//gorm.Model // 内嵌gorm.Model,可以实现软删除
	ID        int64
	Name      string
	Age       int64
	Active    bool
	DeletedAt gorm.DeletedAt //通过这个时间戳实现软删除
}

func InitDB5() {
	//Data Source Name 的缩写，可以理解为数据库连接配置字符串。
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`
	var err error
	db5, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		//Fatal(...)：记录严重错误日志，然后终止程序。
		zap.L().Fatal("failed to connect database", zap.Error(err))

	}
	//记录初始化成功日志
	zap.L().Info("database connected")
}
func main() {
	// 初始化全局日志，否则 zap.L() 是空实现，什么都不会输出
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)
	defer logger.Sync()
	//连接Mysql数据库
	InitDB5()
	//创建表 自动迁移，把结构体和数据表进行对应
	if err := db5.AutoMigrate(&User5{}); err != nil {
		zap.L().Error("migrate failed", zap.Error(err))
	}

	//创建
	//u1 := User5{Name: "ww", Age: 18, Active: true}
	//db5.Create(&u1)
	//u2 := User5{Name: "qq", Age: 20, Active: false}
	//db5.Create(&u2)
	//u3 := User5{Name: "qqq", Age: 20, Active: false}
	//db5.Create(&u3)
	//u4 := User5{Name: "www", Age: 20, Active: false}
	//db5.Create(&u4)

	//1.删除记录
	//警告删除记录时，请确保主键字段有值，GORM 会通过主键去删除记录，如果主键为空，GORM 会删除该 model 的所有记录。
	//删除现有记录
	//var u = User5{}
	//u.ID = 1 //主键有值
	//db5.Debug().Delete(&u)
	////DELETE FROM `user5` WHERE `user5`.`id` = 1

	//var u = User5{}
	//u.Name = "www"
	//db5.Debug().Delete(&u)
	////DELETE FROM `user5`
	//删掉 user5s 表里所有数据，`u.Name="www"` 完全没用，不会作为删除条件！

	//为删除 SQL 添加额外的 SQL 操作.是专门给 SQL Server 适配器实现的
	//db.Set("gorm:delete_option", "OPTION (OPTIMIZE FOR UNKNOWN)").Delete(&email)
	//DELETE from emails where id=10 OPTION (OPTIMIZE FOR UNKNOWN);

	//2.批量删除
	//删除全部匹配的记录
	//db5.Debug().Where("Name LIKE ?", "qqq").Delete(&User5{})
	//DELETE FROM `user5` WHERE Name LIKE 'qqq'.物理无gorm.Model // 无内嵌gorm.Model

	//db5.Debug().Delete(User5{}, "email LIKE ?", "ww")
	// DELETE FROM `user5` WHERE email LIKE 'ww '

	//db5.Debug().Where("age<?", 18).Delete(&User5{})
	//DELETE FROM `user5` WHERE age<18

	//db5.Debug().Delete(&User5{}, []int{1, 2, 3})
	//DELETE FROM `user5` WHERE `user5`.`id` IN (1,2,3)

	//db5.Debug().Delete(&User5{}, 1)
	//DELETE FROM `user5` WHERE `user5`.`id` = 1

	//db5.Debug().Delete(&User5{ID: 1})
	//DELETE FROM `user5` WHERE `user5`.`id` = 1
	//不使用Where条件时，要有删除条件，比如主键，普通字段不会自动成为删除条件

	//不合规
	//db5.Debug().Delete(&User5{Name: "qq"})//WHERE conditions required

	//3.软删除
	//如果一个 model 有 DeletedAt 字段，他将自动获得软删除的功能！ 当调用 Delete 方法时， 记录不会真正的从数据库中被删除， 只会将DeletedAt 字段的值会被设置为当前时间
	//var user User5
	//user.ID = 1
	//db5.Debug().Delete(&user)
	//UPDATE `user5` SET `deleted_at`='2026-11-03 21:52:10.312' WHERE `user5`.`id` = 1 AND `user5`.`deleted_at` IS NULL

	//批量删除
	//db5.Where("age = ?", 20).Delete(&User5{})
	//UPDATE users SET deleted_at="2013-10-29 10:23" WHERE age = 20;

	//查询记录时会忽略被软删除的记录
	//db5.Where("age = 20").Find(&user)
	//SELECT * FROM users WHERE age = 20 AND deleted_at IS NULL;

	//Unscoped 方法可以查询被软删除的记录
	//var u1 []User5
	//db5.Debug().Unscoped().Where("age = 20").Find(&u1)
	//fmt.Printf("%+v\n", u1)
	//SELECT * FROM user5 WHERE age = 20;
	//[{Model:{ID:2 CreatedAt:2026-10-31 20:40:33.503 +0800 CST UpdatedAt:2026-10-31 20:40:33.503 +0800 CST DeletedAt:{Time:0001-01-01 00:00:00 +0000 UTC Valid:false}} Name:qq Age:20 Active:false} {Model:{ID:3 CreatedAt:2026-10-31 20:40:33.506 +0800 CST UpdatedAt:2026-10-31 20:40:33.506 +0800 CST DeletedAt:{Time:0001-01-01 00:00:00 +0000 UTC Valid:false}} Name:qqq Age:20 Active:false} {Model:{ID:4 CreatedAt:2026-10-31 20:40:33.511 +0800 CST UpdatedAt:2026-10-31 20:40:33.511 +0800 CST DeletedAt:{Time:2026-10-31 20:46:58.149 +0800 CST Valid:true}} Name:www Age:20 Active:false} {Model:{ID:6 CreatedAt:2026-10-31 20:41:07.779 +0800 CST UpdatedAt:2026-10-31 20:41:07.779 +0800 CST DeletedAt:{Time:0001-01-01 00:00:00 +0000 UTC Valid:false}} Name:qq Age:20 Active:false} {Model:{ID:7 CreatedAt:2026-10-31 20:41:07.782 +0800 CST UpdatedAt:2026-10-31 20:41:07.782 +0800 CST DeletedAt:{Time:0001-01-01 00:00:00 +0000 UTC Valid:false}} Name:qqq Age:20 Active:false} {Model:{ID:8 CreatedAt:2026-10-31 20:41:07.786 +0800 CST UpdatedAt:2026-10-31 20:41:07.786 +0800 CST DeletedAt:{Time:2026-10-31 20:46:58.149 +0800 CST Valid:true}} Name:www Age:20 Active:false} {Model:{ID:10 CreatedAt:2026-10-31 20:42:54.456 +0800 CST UpdatedAt:2026-10-31 20:42:54.456 +0800 CST DeletedAt:{Time:0001-01-01 00:00:00 +0000 UTC Valid:false}} Name:qq Age:20 Active:false} {Model:{ID:11 CreatedAt:2026-10-31 20:42:54.459 +0800 CST UpdatedAt:2026-10-31 20:42:54.459 +0800 CST DeletedAt:{Time:0001-01-01 00:00:00 +0000 UTC Valid:false}} Name:qqq Age:20 Active:false} {Model:{ID:12 CreatedAt:2026-10-31 20:42:54.466 +0800 CST UpdatedAt:2026-10-31 20:42:54.466 +0800 CST DeletedAt:{Time:2026-10-31 20:46:58.149 +0800 CST Valid:true}} Name:www Age:20 Active:false}]

	//4.物理删除
	// Unscoped 方法可以物理删除记录
	//db5.Debug().Unscoped().Where("name=?", "www").Delete(&User5{})
	//DELETE FROM `user5` WHERE name='www'
}
