package main

import (
	"go.uber.org/zap" //这是一个第三方日志库，常用于记录程序运行过程中的信息、警告和错误。
	// L()：获取全局 Logger。
	//zap.L().Info("数据库连接成功")*9
	//zap.L().Error("数据库连接失败")
	"gorm.io/driver/mysql" //GORM 的 MySQL 驱动,让 GORM 能够使用 MySQL 数据库。
	"gorm.io/gorm"         //在底层数据库接口之上提供更方便的 ORM 操作。GORM 核心库，负责 ORM、查询、增删改查、迁移等
)

var db4 *gorm.DB //gorm.DB：GORM提供的数据库操作类型。*gorm.DB：指向 gorm.DB 对象的指针

type User4 struct {
	gorm.Model              // 内嵌gorm.Model
	Name                    string
	Age                     int64
	Active                  bool
	Password                string
	EncryptedClientHelloKey string
}

// 7.修改hooks中的值
// 如果你想修改 BeforeUpdate, BeforeSave 等 Hooks 中更新的值，你可以使用 scope.SetColumn, 例如：
// `BeforeSave`，GORM 内置钩子,在这条记录保存到数据库之前（Create / Update 都会触发）自动执行，
// 用来把明文密码加密，存到 `EncryptedPassword` 字段，不会把明文密码直接入库。

//	func (user *User4) BeforeSave(tx *gorm.DB) (err error) {
//		if pw, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost); err == nil {
//			tx.Statement.SetColumn("EncryptedPassword", pw)
//		}
//		return
//	}

func InitDB4() {
	//Data Source Name 的缩写，可以理解为数据库连接配置字符串。
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`
	var err error
	//mysql.Open(dsn).将 DSN 交给 GORM 的 MySQL 驱动，告诉驱动应该使用什么连接配置。
	//gorm.Config{}创建一个默认的 GORM 配置对象，并传入它的指针。 & 在这里表示取地址。
	//db：保存 GORM 数据库操作对象，后续用它执行查询、插入、更新等操作。
	db4, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		//Fatal(...)：记录严重错误日志，然后终止程序。
		zap.L().Fatal("failed to connect database", zap.Error(err))

	}
	//记录初始化成功日志
	zap.L().Info("database connected")
}

func main() {
	//初始化全局日志，否则 zap.L() 是空实现，什么都不会输出
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)
	defer logger.Sync()

	//连接Mysql数据库
	InitDB4()
	//创建表 自动迁移，把结构体和数据表进行对应
	if err := db4.AutoMigrate(&User4{}); err != nil {
		zap.L().Error("migrate failed", zap.Error(err))
	}
	//创建
	//u1 := User4{Name: "ww", Age: 18, Active: true}
	//db4.Create(&u1)
	//u2 := User4{Name: "qq", Age: 20, Active: false}
	//db4.Create(&u2)
	//查询
	//var user User4
	//db4.First(&user)
	//更新
	//1.Save
	//默认会更新该对象的所有字段，即使你没有赋值
	//user.Name = "wwww"
	//user.Age = 19
	////db4.Debug().Save(&user)
	//UPDATE `user4` SET `created_at`='2026-10-31 16:54:08.626',`updated_at`='2026-10-31 16:56:53.342',`deleted_at`=NULL,`name`='wwww',`age`=19,`active`=true WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	////2.更新修改字段
	////更新单个属性，如果它有变化
	// db4.Model(&User4{}).Update("name", "hello")
	////UPDATE `user4` SET `name`='hello',`updated_at`='2026-10-31 17:02:05.754' WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	//根据给定的条件更新单个属性
	////db4.Model(&User4{}).Where("active = ?", true).Update("name", "hello")
	//UPDATE `user4` SET `name`='hello',`updated_at`='2026-10-31 17:02:05.759'
	//WHERE active = true AND `user4`.`deleted_at` IS NULL AND `id` = 1

	//使用 map 更新多个属性，只会更新其中有变化的属性
	////db4.Model(&User4{}).Updates(map[string]interface{}{"name": "hello", "age": 18, "active": false})
	//UPDATE `user4` SET `active`=false,`age`=18,`name`='hello',`updated_at`='2026-10-31 17:02:05.763' WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	//使用 struct 更新多个属性，只会更新其中有变化且为非零值的字段
	////db4.Model(&User4{}).Updates(User4{Name: "hello", Age: 18})
	// UPDATE users SET name='hello', age=18, updated_at = '2013-11-17 21:34:10' WHERE id = 111;

	// 警告：当使用 struct 更新时，GORM只会更新那些非零值的字段
	// 对于下面的操作，不会发生任何更新，"", 0, false 都是其类型的零值

	////db4.Model(&User4{}).Updates(User4{Name: "", Age: 0, Active: false})
	//UPDATE `user4` SET `updated_at`='2026-10-31 17:02:05.768'//这些"",0,false都没有更新
	//WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	//3.更新选定字段
	//更新选定字段是可以更新结构体中的零值
	//db4.Debug().Model(&User4{}).Select("age").Updates(map[string]interface{}{"age": 0, "active": true})
	//UPDATE `user4` SET `age`=0,`updated_at`='2026-11-03 21:28:19.22'
	//WHERE `user4`.`deleted_at` IS NULL

	//Omit忽略
	//db4.Model(&User4{}).Omit("name").Updates(map[string]interface{}{"name": "hello", "age": 18, "active": false})
	//UPDATE `user4` SET `active`=false,`age`=18,`updated_at`='2026-10-31 17:20:19.715'
	//WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	//4.无Hook更新
	//上面的更新操作会自动运行 model 的 BeforeUpdate, AfterUpdate 方法，更新 UpdatedAt 时间戳,
	//在更新时保存其 Associations, 如果你不想调用这些方法，你可以使用 UpdateColumn， UpdateColumns

	// 更新单个属性，类似于 `Update`，Updates更新多个属性
	//db4.Model(&User4{}).UpdateColumn("name", "hello")
	//UPDATE `user4` SET `name`='hello' WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	//更新多个属性，类似于 `Updates`

	//db4.Debug().Model(&User4{}).UpdateColumns(User4{Name: "hello", Age: 18})
	//UPDATE `user4` SET `name`='hello',`age`=18 WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	//5.批量更新
	//批量更新时Hooks（钩子函数）不会运行。
	//db4.Table("user4").Where("id IN (?)", []int{1, 2}).Updates(map[string]interface{}{"name": "hello", "age": 18})
	//UPDATE `users` SET `age`=18,`name`='hello' WHERE id IN (1,2)

	//使用 struct 更新时，只会更新非零值字段，若想更新所有字段，请使用map[string]interface{}
	//db4.Model(&User4{}).Debug().Updates(User4{Name: "hello", Age: 18})
	// UPDATE `user4` SET `updated_at`='2026-10-31 17:27:10.307',`name`='hello',`age`=18
	//WHERE `user4`.`deleted_at` IS NULL

	// 使用 `RowsAffected` 获取更新记录总数
	//affected := db4.Model(&User4{}).Updates(User4{Name: "hello", Age: 18}).RowsAffected
	//println(affected)

	//6.使用SQL表达式更新
	//db4.Model(&User4{}).Debug().Update("age", gorm.Expr("age * ? + ?", 2, 100))
	//UPDATE `user4` SET `age`=age * 2 + 100,`updated_at`='2026-10-31 19:53:39.011' WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	//db4.Model(&User4{}).Debug().UpdateColumn("age", gorm.Expr("age - ?", 1))
	//UPDATE `user4` SET `age`=age - 1 WHERE `user4`.`deleted_at` IS NULL AND `id` = 1

	//db4.Model(&User4{}).Debug().Where("age > 10").UpdateColumn("age", gorm.Expr("age - ?", 1))
	//UPDATE `user4` SET `age`=age - 1 WHERE age > 10 AND `user4`.`deleted_at` IS NULL AND `id` = 1

	//7.其他更新选项
	// 为 update SQL 添加其它的 SQL
	//`orm:update_option` 提示是专门给 SQL Server 适配器实现的
	//db4.Model(&User4{}).Debug().Set("gorm:update_option", "OPTION (OPTIMIZE FOR UNKNOWN)").Update("name", "hello")
	//`gorm:update_option` 是 GORM 内置特殊 key：给生成出来的 UPDATE 语句末尾追加 OPTION 提示，属于追加 SQL 后缀的能力，只对 Update / Updates 生效
	//`OPTIMIZE FOR UNKNOWN`：
	//告诉优化器：不要拿本次实际参数值去评估行数，用统计信息的平均分布估算，生成一个通用、不容易翻车的稳定计划，牺牲一点极致性能，解决参数嗅探导致的计划缓存翻车。

}
