package main

import (
	"database/sql" //Go 标准数据库接口
	"fmt"

	//它定义了一套通用的数据库操作方式，例如：
	//- sql.DB：管理数据库连接。
	//- sql.Rows：表示查询返回的多行数据。
	//- sql.Tx：表示一个数据库事务。
	//- sql.NullString：表示可能为空的字符串数据。
	"time"

	"go.uber.org/zap" //这是一个第三方日志库，常用于记录程序运行过程中的信息、警告和错误。
	"gorm.io/gorm/schema"

	// L()：获取全局 Logger。
	//zap.L().Info("数据库连接成功")*9
	//zap.L().Error("数据库连接失败")
	"gorm.io/driver/mysql" //GORM 的 MySQL 驱动,让 GORM 能够使用 MySQL 数据库。
	"gorm.io/gorm"         //在底层数据库接口之上提供更方便的 ORM 操作。GORM 核心库，负责 ORM、查询、增删改查、迁移等
)

var db1 *gorm.DB //gorm.DB：GORM提供的数据库操作类型。*gorm.DB：指向 gorm.DB 对象的指针

// 默认字段名为ID的作为主键
// `gorm:"primary_key"`

type User1 struct {
	gorm.Model   // 内嵌gorm.Model
	Name         string
	Age          sql.NullInt64 `gorm:"column:user_age"` //零值类型
	Birthday     *time.Time
	Email        string  `gorm:"type:varchar(100);unique_index"` //不重复的index
	Role         string  `gorm:"size:255"`                       // 设置字段大小为255
	MemberNumber *string `gorm:"unique;not null"`                // 设置会员号（member number）唯一并且不为空
	Num          int     `gorm:"AUTO_INCREMENT"`                 // 设置 num 为自增类型
	Address      string  `gorm:"index:addr"`                     // 给address字段创建名为addr的索引
	IgnoreMe     int     `gorm:"-"`                              // 忽略本字段
}

// 表名默认为结构体表名的小写复数，animals
type Animal struct {
	AnimalID int64 `gorm:"primary_key"` //数据库中列名animal_id
	Name     string
	Age      int64
}

// 起个表名，在数据库中新建一个表名，加前缀对这个不起作用了
func (Animal) TableName() string {
	return "aaanimal"
}
func InitDB1() {
	//Data Source Name 的缩写，可以理解为数据库连接配置字符串。
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`
	var err error
	//mysql.Open(dsn).将 DSN 交给 GORM 的 MySQL 驱动，告诉驱动应该使用什么连接配置。
	//gorm.Config{}创建一个默认的 GORM 配置对象，并传入它的指针。 & 在这里表示取地址。
	//db：保存 GORM 数据库操作对象，后续用它执行查询、插入、更新等操作。
	db1, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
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
	InitDB1()
	//创建表 自动迁移，把结构体和数据表进行对应
	//db.AutoMigrate(&User1{})
	if err := db1.AutoMigrate(&Animal{}); err != nil {
		zap.L().Error("migrate failed", zap.Error(err))
	}
	//使用User1结构体创建名为user11s的表，加前缀对这个也不起作用
	if err := db1.Table("user11s").AutoMigrate(&User1{}); err != nil {
		zap.L().Error("migrate user failed", zap.Error(err))
	}
	zap.L().Info("migrate success")
	//创建数据行
	a1 := Animal{1, "兔子", 2}
	db1.Create(&a1)
	a2 := Animal{2, "小狗", 3}
	db1.Create(&a2)
	//查询
	var u Animal
	db1.First(&u) //第一条插入记录，把第一条主键的id赋给了u
	fmt.Printf("u:%#v\n", u)
	u.AnimalID = 2 //这样删除了2号
	//更新/第一条插入记录,此时u.AnimalID =1
	db1.Model(&u).Update("age", 42)
	//删除/第一条插入记录，此时u.AnimalID =1
	db1.Delete(&u)
}
