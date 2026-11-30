package main

import (
	"database/sql"
	"fmt"

	"go.uber.org/zap" //这是一个第三方日志库，常用于记录程序运行过程中的信息、警告和错误。
	"gorm.io/gorm/schema"
	// L()：获取全局 Logger。
	//zap.L().Info("数据库连接成功")*9
	//zap.L().Error("数据库连接失败")
	"gorm.io/driver/mysql" //GORM 的 MySQL 驱动,让 GORM 能够使用 MySQL 数据库。
	"gorm.io/gorm"         //在底层数据库接口之上提供更方便的 ORM 操作。GORM 核心库，负责 ORM、查询、增删改查、迁移等
)

// 1.定义模型
type User2 struct {
	ID int64
	//Name *string `gorm:"default:'wwq'"` //默认值 ，*可以传空值
	Name sql.NullString `gorm:"default:'wwq'"` //sql.NullString可以传空值，实现了Scanner/Valuer接口
	Age  int
}

var db2 *gorm.DB //gorm.DB：GORM提供的数据库操作类型。*gorm.DB：指向 gorm.DB 对象的指针

func InitDB2() {
	//Data Source Name 的缩写，可以理解为数据库连接配置字符串。
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`
	var err error
	//mysql.Open(dsn).将 DSN 交给 GORM 的 MySQL 驱动，告诉驱动应该使用什么连接配置。
	//gorm.Config{}创建一个默认的 GORM 配置对象，并传入它的指针。 & 在这里表示取地址。
	//db：保存 GORM 数据库操作对象，后续用它执行查询、插入、更新等操作。
	db2, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		//GORM会在执行SQL时，把生成的SQL语句和参数打印在日志里
		//Logger: logger.Default.LogMode(logger.Info),
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "prefix_", //设置全局表名前缀
			SingularTable: true,      //禁用复数，表名不加s
		},
	})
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
	InitDB2()
	//2.把模型和数据库中的表对应起来
	db2.AutoMigrate(&User2{})
	//3.创建记录
	////在代码层面创建一个对象,
	//所有字段的零值,比如 0,"",false 或者其它零值，都不会保存到数据库内，但会使用他们的默认值。
	//如果你想避免这种情况，可以考虑使用指针或实现Scanner/Valuer接口，比如:
	//u := User{Name: new(string), Age: 22} //new(string)得到一个空的字符串指针,new(int)得到一个空的int类型
	u := User2{Name: sql.NullString{String: "", Valid: true}, Age: 22}
	//true表示写入我传入的值

	//ID是主键会自动生成，自增主键,所以这里不用传ID参数
	//Debug(),GORM会在执行SQL时，把生成的SQL语句和参数打印在日志里
	result := db2.Debug().Create(&u)
	if err := result.Error; err != nil {
		zap.L().Fatal("failed to create user", zap.Error(err))
	}
	zap.L().Info("user created")
	fmt.Println("影响的行数：%d \n", result.RowsAffected)
}
