package main

import (
	//"time"

	_ "time"

	"go.uber.org/zap" //这是一个第三方日志库，常用于记录程序运行过程中的信息、警告和错误。
	// L()：获取全局 Logger。
	//zap.L().Info("数据库连接成功")*9
	//zap.L().Error("数据库连接失败")
	"gorm.io/driver/mysql" //GORM 的 MySQL 驱动,让 GORM 能够使用 MySQL 数据库。
	"gorm.io/gorm"         //在底层数据库接口之上提供更方便的 ORM 操作。GORM 核心库，负责 ORM、查询、增删改查、迁移等
)

// 1.定义模型
type User3 struct {
	gorm.Model
	Name string
	Age  int64
}
type Order struct {
	gorm.Model
	ID            uint
	Amount        int64
	pay_mode_sign string
	status        string
}

var db3 *gorm.DB //gorm.DB：GORM提供的数据库操作类型。*gorm.DB：指向 gorm.DB 对象的指针
func AmountGreaterThan1000(db3 *gorm.DB) *gorm.DB {
	return db3.Where("amount > ?", 1000)
}

func PaidWithCreditCard(db3 *gorm.DB) *gorm.DB {
	return db3.Where("pay_mode_sign = ?", "CC")
}

func PaidWithCod(db3 *gorm.DB) *gorm.DB {
	return db3.Where("pay_mode_sign = ?", "C")
}

func OrderStatus(status []string) func(db3 *gorm.DB) *gorm.DB {
	return func(db3 *gorm.DB) *gorm.DB {
		return db3.Scopes(AmountGreaterThan1000).Where("status IN (?)", status)
	}
}
func InitDB3() {
	//Data Source Name 的缩写，可以理解为数据库连接配置字符串。
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`
	var err error
	//mysql.Open(dsn).将 DSN 交给 GORM 的 MySQL 驱动，告诉驱动应该使用什么连接配置。
	//gorm.Config{}创建一个默认的 GORM 配置对象，并传入它的指针。 & 在这里表示取地址。
	//db：保存 GORM 数据库操作对象，后续用它执行查询、插入、更新等操作。
	db3, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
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

	//1.连接Mysql数据库
	InitDB3()
	//2.把模型和数据库中的表对应起来
	db3.AutoMigrate(&User3{})
	db3.AutoMigrate(&Order{})
	//3.创建记录
	//u1 := User3{Name: "ww", Age: 19}
	//db3.Create(&u1)
	//u2 := User3{Name: "qq", Age: 20}
	//db3.Create(&u2)
	//u3 := User3{Name: "gg", Age: 21}
	//db3.Create(&u3)
	//u1 := Order{ID: 1, Amount: 100, pay_mode_sign: "CC", status: "paid"}
	//d3 := db3.Create(&u1)
	//u2 := Order{ID: 2, Amount: 1000, pay_mode_sign: "C", status: "shipped"}
	//d3.Create(&u2)
	//u3 := Order{ID: 3, Amount: 500, pay_mode_sign: "CC", status: "shipped"}
	//d3.Create(&u3)
	//4.一般查询

	// 根据主键查询第一条记录
	//db3.First(&user) //把记录存入user
	//SELECT * FROM users ORDER BY id LIMIT 1;
	//fmt.Printf("u:%#v\n", user)

	//随机获取一条记录
	//db3.Take(&user)
	// SELECT * FROM users LIMIT 1;
	//fmt.Printf("u:%#v\n", user1)

	//根据主键查询最后一条记录
	//db3.Last(&user)
	//SELECT * FROM users ORDER BY id DESC LIMIT 1;
	//fmt.Printf("u:%#v\n", user)

	//查询所有的记录
	//db3.Find(&user)
	//11.传入结构体。var user3 User3.得到第一条数据
	// SELECT * FROM user3;
	//22.传入切片，var user3 []User3，得到所有数据
	//fmt.Printf("u:%#v\n", user)

	////查询指定的某条记录(仅当主键为整型时可用)
	//db3.First(&user, 2)//查询主键等于 10 的这条数据
	//// SELECT * FROM users WHERE id = 2;
	//fmt.Printf("u:%#v\n", user)

	////5.普通SQL查询
	//Where负责设置条件，调用First,Find，Last,,,才执行
	//db3.Where("name = ?", "ww").First(&user)
	////SELECT * FROM users WHERE name = 'ww' limit 1;

	//var user1 []User3
	//db3.Where("name = ?", "ww").Find(&user1)
	////SELECT * FROM users WHERE name = 'ww';

	//// <> 不等于
	//db3.Where("name <> ?", "ww").Find(&user)
	////SELECT * FROM users WHERE name <> 'ww';

	////IN 在指定集合中
	//db3.Where("name IN (?)", []string{"ww", "qq"}).Find(&user)
	//// SELECT * FROM users WHERE name in ('ww','qq');

	//// LIKE  模糊查询
	//db3.Where("name LIKE ?", "%w%").Find(&user)
	////SELECT * FROM users WHERE name LIKE '%w%';

	////Time
	//lastWeek := time.Now().AddDate(0, 0, -7) //获取当前时间并减去7天
	//db3.Debug().Where("updated_at > ?", lastWeek).Find(&user)
	//// SELECT * FROM `user3` WHERE updated_at > '2026-10-27 16:41:30.453' AND `user3`.`deleted_at` IS NULL

	////BETWEEN
	//today := time.Now()
	//db3.Debug().Where("created_at BETWEEN ? AND ?", lastWeek, today).Find(&user)
	////SELECT * FROM `user3` WHERE (created_at BETWEEN '2026-10-27 16:41:30.453' AND '2026-11-03 16:41:30.455') AND `user3`.`deleted_at` IS NULL

	////6.Struct&map查询

	////Struct
	//var user User3
	//db3.Debug().Where(&User3{Name: "ww", Age: 0}).First(&user)
	////当age=0时 SELECT * FROM `user3` WHERE `user3`.`name` = 'ww' AND `user3`.`deleted_at` IS NULL ORDER BY `user3`.`id` LIMIT 1
	////SELECT * FROM `user3` WHERE (`user3`.`name` = 'ww' AND `user3`.`age` = 20) AND `user3`.`deleted_at` IS NULL ORDER BY `user3`.`id` LIMIT 1
	////当通过结构体进行查询时，GORM将会只通过非零值字段查询，这意味着如果你的字段值为 0，false或者其他零值时，将不会被用于构建查询条件，例如：
	////你可以使用指针或实现 Scanner/Valuer 接口来避免这个问题.
	//// Map
	//db3.Debug().Where(map[string]interface{}{"name": "ww", "age": 0}).Find(&user)
	////SELECT * FROM `user3` WHERE (`user3`.`age` = 20 AND `user3`.`name` = 'ww') AND `user3`.`deleted_at` IS NULL

	////主键的切片
	//db3.Where([]int64{20, 21, 22}).Find(&user)
	////SELECT * FROM user3 WHERE id IN (20, 21, 22);

	////6.Not条件

	//db3.Not("name", "qq").First(&user)
	////SELECT * FROM user3 WHERE name <> "qq" LIMIT 1;

	//// Not In
	//db3.Not("name", []string{"ww", "qq"}).Find(&user3)
	//// SELECT * FROM user3 WHERE name NOT IN ("ww", "qq");

	//// Not In 主键
	//db3.Not([]int64{1, 2, 3}).First(&user)
	//// SELECT * FROM user3 WHERE id NOT IN (1,2,3);

	//db3.Not([]int64{}).First(&user)
	//// SELECT * FROM user3 ORDER BY id LIMIT 1;

	//db3.Not("name = ?", "ww").First(&user)
	////SELECT * FROM users WHERE NOT(name = "ww");

	////Struct
	//db3.Debug().Not(User3{Name: "ww"}).First(&user)
	////SELECT * FROM `user3` WHERE `user3`.`name` <> 'ww' AND `user3`.`deleted_at` IS NULL ORDER BY `user3`.`id` LIMIT 1

	////7.OR查询

	//db3.Debug().Where("role = ?", "admin").Or("role = ?", "super_admin").Find(&user)
	////SELECT * FROM `user3` WHERE (role = 'admin' OR role = 'super_admin') AND `user3`.`deleted_at` IS NULL

	////Struct
	//db3.Where("name = 'qq'").Or(User3{Name: "ww"}).Find(&user)
	////SELECT * FROM users WHERE name = 'qq' OR name = 'ww';

	//// Map
	//db3.Where("name = 'ww'").Or(map[string]interface{}{"name": "qq"}).Find(&user)
	////SELECT * FROM users WHERE name = 'ww' OR name = 'qq';

	////8.内联查询

	////根据主键获取记录（只适用于整型主键）
	//db3.First(&user, 23)
	////SELECT * FROM users WHERE id = 23 LIMIT 1;
	//var user User3
	////根据主键获取记录，如果它是一个非整形主键
	//db3.Debug().First(&user, "id = ?", "string_primary_key")
	////SELECT * FROM `user3` WHERE id = 'string_primary_key' AND `user3`.`deleted_at` IS NULL ORDER BY `user3`.`id` LIMIT 1

	//db3.Find(&user, "name = ?", "ww")
	////SELECT * FROM users WHERE name = "ww";

	//db3.Find(&user, "name <> ? AND age > ?", "ww", 20)
	////SELECT * FROM users WHERE name <> "ww" AND age > 20;
	//var user User3
	////Struct
	//db3.Debug().Find(&user, User3{Age: 20})
	////SELECT * FROM `user3` WHERE `user3`.`age` = 20 AND `user3`.`deleted_at` IS NULL
	////当内联条件与多个立即执行方法一起使用时, 内联条件不会传递给后面的立即执行方法。
	////where()设置的条件会传递给紧随其后的那个立即执行方法（如 find、select），但执行完毕后，这些条件通常会被清空，不会自动传递给下一次全新的查询。
	////立即执行方法：是指那些会立即生成 SQL 语句并发送到数据库的方法，一般是CRUD方法：
	////Create , First , Find , Take , Save , UpdateXXX , Delete , Scan , Row , Rows ...

	////9.额外查询选项
	////为查询 SQL 添加额外的 SQL 操作
	//var user User3
	//db3.Set("Gorm:query_option", "FOR UPDATE").First(&user, 10)
	////SELECT * FROM users WHERE id = 10 FOR UPDATE;
	////FOR UPDATE 是 SQL 标准里的悲观锁语法。它的作用是：在查询到这条记录的同时，
	////立刻在数据库里给它加上排他锁。在包含这个查询的事务提交或回滚之前，
	////其他任何事务都无法修改（甚至根据数据库隔离级别，可能无法读取）这一行数据，
	////必须排队等待。这通常用于保证数据一致性，防止并发冲突。

	////10.FirstOrInit
	////获取匹配的第一条记录，否则根据给定的条件初始化一个新的对象（仅支持struct和map条件）

	////未找到,
	////找名字为non_existing的用户，数据库中找不到，用给定的Name给传入的user初始化,其他值默认为0
	////注意，这条数据没有插入数据库

	//db3.Debug().FirstOrInit(&user, User3{Name: "non_existing"})
	//fmt.Printf("user:%#v\n", user)
	//SELECT * FROM `user3` WHERE `user3`.`name` = 'non_existing' AND `user3`.`deleted_at` IS NULL ORDER BY `user3`.`id` LIMIT 1
	////User{ID:0,Name:"non_existing", Age:0}

	////找到，使用where提供查询条件
	//db3.Where(User3{Name: "ww"}).FirstOrInit(&user)
	//fmt.Printf("user:%#v\n", user)
	////User{Id: 0, Name: "ww", Age: 19}

	//db3.FirstOrInit(&user, map[string]interface{}{"name": "ww"})
	//fmt.Printf("user:%#v\n", user)
	////查询已存在的name为ww的数据
	////user -> User{Id: 1, Name: "ww", Age: 19}

	////11.Attrs

	////如果记录未找到，将使用参数初始化Struct
	////未找到
	//db3.FirstOrInit(&user, map[string]interface{}{"name": "oo"})
	//fmt.Printf("user:%#v\n", user)
	////User{Id: 0, Name: "oo", Age: 0}

	//db3.Where(User3{Name: "non_existing"}).Attrs(User3{Age: 20}).FirstOrInit(&user)
	////User{Name: "non_existing", Age: 20}
	//Attrs(User{Age: 20})为找到对应的Age赋值为20

	//db3.Where(User3{Name: "non_existing"}).Attrs("age", 20).FirstOrInit(&user)
	//// SELECT * FROM USERS WHERE name = 'non_existing';
	//// User{Name: "non_existing", Age: 20}

	////找到,就不把Attrs里的值赋值给Users了

	//db3.Where(User3{Name: "ww"}).Attrs(User3{Age: 30}).FirstOrInit(&user)
	//fmt.Printf("user:%#v\n", user)
	////SELECT * FROM USERS WHERE name = 'ww';
	////user -> User{Id: 1, Name: "ww", Age: 19}

	////12.Assign

	//// 未找到,Assign里面的内容赋值给Users
	//user = User3{}
	//db3.Where(User3{Name: "non_existing"}).Assign(User3{Age: 20}).FirstOrInit(&user)
	//// user -> User{Name: "non_existing", Age: 20}

	//// 找到,Assign里面的内容赋值给Users
	//db3.Where(User3{Name: "ww"}).Assign(User3{Age: 30}).FirstOrInit(&user)
	////SELECT * FROM USERS WHERE name = 'ww';
	//// user -> User{Id: 1, Name: "ww", Age: 30}

	////13.FirstOrCreate

	////获取匹配的第一条记录，否则根据给的的条件创建一个新的记录（仅支持Struct和map条件）
	////未找到
	//db3.FirstOrCreate(&user, User3{Name: "non_existing"})
	//fmt.Printf("user:%#v\n", user)
	////INSERT INTO "users" (name) VALUES ("non_existing");
	////User{Id:4, Name: "non_existing",Age:0}

	//// 找到
	//db3.Where(User3{Name: "ww"}).FirstOrCreate(&user)
	//fmt.Printf("user:%#v\n", user)
	////User{Id:1, Name: "ww",Age:19}

	////14.FirstOrCreate+Attrs,如果记录未找到，将使用参数创建struct并保存到结构体
	////未找到

	//db3.Where(User3{Name: "non_existing"}).Attrs(User3{Age: 20}).FirstOrCreate(&user)
	////SELECT * FROM users WHERE name = 'non_existing';
	////INSERT INTO "users" (name, age) VALUES ("non_existing", 20);
	////User{Id: 5, Name: "non_existing1", Age: 20}

	//// 找到

	//db3.Where(User3{Name: "ww"}).Attrs(User3{Age: 30}).FirstOrCreate(&user)
	////SELECT * FROM users WHERE name = 'ww';
	////User{Id: 1, Name: "ww", Age: 20}

	////15.FirstOrCreate+Assign,无论记录是否未找到，都将使用参数创建struct并保存到结构体
	//// 未找到

	//db3.Where(User3{Name: "non_existing2"}).Assign(User3{Age: 20}).FirstOrCreate(&user)
	////SELECT * FROM users WHERE name = 'non_existing';
	////INSERT INTO "users" (name, age) VALUES ("non_existing", 20);
	////User{Id: 6, Name: "non_existing2", Age: 20}
	////找到

	//db3.Where(User3{Name: "ww"}).Assign(User3{Age: 30}).FirstOrCreate(&user)
	////修改了原来存在数据库中的值
	////SELECT * FROM users WHERE name = 'ww';
	////UPDATE users SET age=30 WHERE id = 111;
	////user -> User{Id: 1, Name: "ww", Age: 30}

	////16.高级查询+子查询

	//db3.Where("amount > ?", db3.Table("orders").Select("AVG(amount)").Where("state = ?", "paid")).Find(&user)
	//// SELECT * FROM "user" WHERE "orders"."deleted_at" IS NULL AND amount > (SELECT AVG(amount) FROM orders WHERE state = 'paid')
	////deleted_at = 软删除标记字段（GORM 自带）,> 软删除：不是真的把数据从库里删掉！只是打一个删除标记**GORM
	////- 如果这条记录没被删除：`deleted_at` = `NULL`

	////17.高级查询+选择字段

	//db3.Select("name, age").Find(&user)
	//// SELECT name, age FROM users;

	//db3.Select([]string{"name", "age"}).Find(&user)
	//// SELECT name, age FROM users;

	//db3.Debug().Table("user3").Select("COALESCE(age,?)", 42).Rows()
	////`COALESCE(a,b)` 函数作用：返回第一个不为 NULL 的值,Table("users"),直接指定表名，不走模型默认表名推断
	//// SELECT COALESCE(age,'42') FROM user3;
	////`.Rows()`和 `.Find()` 不一样：
	////.Find(&users)`：自动扫描结果到结构体切片 .Rows()`：返回 `*sql.Rows`，需要你自己手动循环遍历、scan取值,适合手动处理原始结果集

	////18.高级查询+排序

	//db3.Debug().Order("age desc, name").Find(&user)
	////  SELECT * FROM `user3` WHERE `user3`.`deleted_at` IS NULL ORDER BY age desc, name
	//// 多字段排序

	//db3.Debug().Order("age desc").Order("name").Find(&user)
	//////SELECT * FROM `user3` WHERE `user3`.`deleted_at` IS NULL ORDER BY age desc,name

	////19.高级查询+数量

	//// Limit

	//db3.Debug().Limit(3).Find(&user)
	////SELECT * FROM `user3` WHERE `user3`.`deleted_at` IS NULL LIMIT 3

	//// -1 取消 Limit 条件
	//db3.Debug().Limit(10).Find(&user).Limit(-1).Find(&user1)
	////SELECT * FROM `user3` WHERE `user3`.`deleted_at` IS NULL LIMIT 10; (user)
	////SELECT * FROM `user3` WHERE `user3`.`deleted_at` IS NULL ; (user1),没有受limit条件限制

	////20.高级查询+偏移

	////指定开始返回记录前要跳过的记录数
	//db3.Debug().Offset(3).Find(&user)
	// SELECT * FROM `user3` WHERE `user3`.`deleted_at` IS NULL OFFSET 3
	////-1表示取消Offset条件
	//GORM 在 MySQL 下，Offset 不能单独用，分页必须 `Limit + Offset` 成对出现。
	// 跳过2条，取10条
	//db3.Debug().Limit(3).Offset(1).Find(&user).Limit(3).Offset(-1).Find(&user1)
	//// SELECT * FROM `user3` WHERE `user3`.`deleted_at` IS NULL LIMIT 3 OFFSET 1
	////SELECT * FROM `user3` WHERE `user3`.`deleted_at` IS NULL LIMIT 3

	////21.高级查询+总数

	//// 总数 Count，该 model 能获取的记录总数。

	//user使用切片
	//db3.Debug().Where("name = ?", "ww").Or("name = ?", "qq").Find(&user).Count(&count)
	////SELECT * FROM `user3` WHERE (name = 'ww' OR name = 'qq') AND `user3`.`deleted_at` IS NULL
	////SELECT count(*) FROM `user3` WHERE (name = 'ww' OR name = 'qq') AND `user3`.`deleted_at` IS NULL
	//`Model(&User3{})`：选定操作表（模型 User3）与Table("user3")效果一样
	//var count int64
	//db3.Debug().Model(&User3{}).Where("name = ?", "qq").Count(&count)
	////SELECT count(*) FROM `user3` WHERE name = 'qq' AND `user3`.`deleted_at` IS NULL
	//var count int64
	//err := db3.Model(&User3{}).Where("name = ?", "qq").Count(&count).Error
	//if err != nil {
	//	fmt.Printf("count err:%v\n", err.Error())
	//}
	//fmt.Printf("count:%d\n", count)//count:2
	//db3.Debug().Table("user3").Count(&count)
	////SELECT count(*) FROM `user3`

	//db3.Debug().Table("user3").Select("count(distinct(name))").Count(&count)
	////SELECT count(distinct(name)) FROM `user3`

	////22.Group & Having
	//type Result struct {
	//	Date  time.Time
	//	Total int64
	//}
	//rows, err := db3.Debug().Table("orders").Select("date(created_at) as date, sum(amount) as total").Group("date(created_at)").Rows()
	////SELECT date(created_at) as date, sum(amount) as total FROM `orders`
	////GROUP BY date(created_at)
	//if err != nil {
	//	panic(err)
	//}
	//defer rows.Close()
	//for rows.Next() {
	//	var r Result
	//	db3.ScanRows(rows, &r)
	//	fmt.Printf("result:%+v\n", r)
	//	//result:{Date:2026-11-03 00:00:00 +0800 CST Total:1600}
	//}
	//var results1 []Result
	//db3.Table("orders").Select("date(created_at) as date, sum(amount) as total").Group("date(created_at)").Scan(&results1)
	//fmt.Printf("results1: %+v\n", results1)
	//results1: [{Date:2026-11-03 00:00:00 +0800 CST Total:1600}]

	//type Result1 struct {
	//	Date  time.Time
	//	Total int64
	//}
	//rows, err = db3.Table("orders").Select("date(created_at) as date, sum(amount) as total").Group("date(created_at)").Having("sum(amount) > ?", 100).Rows()
	//if err != nil {
	//	panic(err)
	//}
	//defer rows.Close()
	//for rows.Next() {
	//	var r Result1
	//	db3.ScanRows(rows, &r)
	//	fmt.Printf("r:%#v\n", r)
	//}
	//var results []Result1
	//db3.Debug().Table("orders").Select("date(created_at) as date, sum(amount) as total").Group("date(created_at)").Having("sum(amount) > ?", 100).Scan(&results)
	//fmt.Printf("results:%+v\n", results)
	//SELECT date(created_at) as date, sum(amount) as total FROM `orders`
	//GROUP BY date(created_at)
	// HAVING sum(amount) > 100
	//results:[{Date:2026-11-03 00:00:00 +0800 CST Total:1600}]

	////23.连接
	//// Joins，指定连接条件
	//type Result2 struct {
	//	Date  time.Time
	//	Total int64
	//}
	//rows, err = db3.Table("users").Select("users.name, emails.email").Joins("left join emails on emails.user_id = users.id").Rows()
	//if err != nil {
	//	panic(err)
	//}
	//defer rows.Close()
	//for rows.Next() {
	//	var r Result2
	//	db3.ScanRows(rows, &r)
	//	fmt.Printf("r:%#v\n", r)
	//}
	//var results []Result2
	//db3.Debug().Table("users").Select("users.name, emails.email").Joins("left join emails on emails.user_id = users.id").Scan(&results)
	//fmt.Printf("results:%+v\n", results)
	//SELECT users.name, emails.email FROM `users`
	//left join emails
	//on emails.user_id = users.id
	//results:[]
	//// 多连接及参数
	//var user []User3
	//db3.Debug().Joins("JOIN emails ON emails.user_id = users.id AND emails.email = ?", "jinzhu@example.org").Joins("JOIN credit_cards ON credit_cards.user_id = users.id").Where("credit_cards.number = ?", "411111111111").Find(&user)
	//没有写选择条件，就选择所有的
	//SELECT `user3`.`id`,`user3`.`created_at`,`user3`.`updated_at`,`user3`.`deleted_at`,`user3`.`name`,`user3`.`age` FROM `user3`
	//JOIN emails
	//ON emails.user_id = users.id AND emails.email = 'jinzhu@example.org'
	//JOIN credit_cards
	//ON credit_cards.user_id = users.id
	//WHERE credit_cards.number = '411111111111' AND `user3`.`deleted_at` IS NULL

	////24.Pluck
	//// Pluck，查询 model 中的一个列作为切片，如果您想要查询多个列，您应该使用Scan

	//var ages []int64 //定义 `int64` 切片 `ages`，打算只存 age 这一列的值。
	//db3.Debug().Model(&User3{}).Pluck("age", &ages)
	//SELECT `age` FROM `user3` WHERE `user3`.`deleted_at` IS NULL
	//var names []string
	//db3.Debug().Model(&User3{}).Pluck("name", &names)
	// SELECT `name` FROM `user3` WHERE `user3`.`deleted_at` IS NULL
	//db3.Debug().Table("user3").Pluck("name", &names)
	//SELECT `name` FROM `user3`
	//var ages []int64
	//db3.Debug().Model(&User3{}).Where("age>?", 19).Pluck("age", &ages)
	//SELECT `age` FROM `user3` WHERE age>19 AND `user3`.`deleted_at` IS NULL

	//err:=db3.Model(&User3{}).Where("age>?", 19).Pluck("age", &ages).Error
	//if err != nil {
	//	fmt.Printf("err %v\n", err.Error())
	//}
	//fmt.Printf("age:%+v", ages)//age:[20 21 20 21]

	////25.扫描Scan
	////进行查询，并将结果映射到目标变量，一个 struct中.
	//type Result3 struct {
	//	Name string
	//	Age  int
	//}
	//var result Result3
	//db3.Debug().Table("user3").Select("name, age").Where("name = ?", "ww").Scan(&result)
	//SELECT name, age FROM `users` WHERE name = 'ww'
	//fmt.Printf("result:%+v\n", result) //result:{Name:ww Age:19}

	////原生 SQL
	//db3.Raw("SELECT name, age FROM users WHERE name = ?", "ww").Scan(&result)

	////26.链式操作

	//// Method Chaining, Gorm 实现了链式操作接口，所以你可以把代码写成这样:
	//// 创建一个查询
	//tx := db3.Where("name = ?", "ww")
	//// 添加更多条件
	//someCondition := true
	//if someCondition {
	//	tx = tx.Where("age = ?", 20)
	//} else {
	//	tx = tx.Where("age = ?", 30)
	//}
	//
	//yetAnotherCondition := false
	//if yetAnotherCondition {
	//	tx = tx.Where("active = ?", 1)
	//}
	//// 在调用立即执行方法前不会生成 Query 语句，借助这个特性你可以创建一个函数来处理一些通用逻辑。

	////28.链式操作+范围
	//// Scopes，Scope是建立在链式操作的基础之上的。通用业务查询片段
	//// 基于它，你可以抽取一些通用逻辑，写出更多可重用的函数库。一次定义，到处调用

	//var orders []Order
	//db3.Scopes(AmountGreaterThan1000, PaidWithCreditCard).Find(&orders)
	//fmt.Printf("order:%+v\n", orders)
	// SELECT * FROM `orders` WHERE amount > 1000 AND pay_mode_sign = 'C'
	//order:[]
	//// 查找所有金额大于 1000 的信用卡订单
	//db3.Scopes(AmountGreaterThan1000, PaidWithCod).Find(&orders)
	//// 查找所有金额大于 1000 的 COD 订单
	//db3.Scopes(AmountGreaterThan1000, OrderStatus([]string{"paid", "shipped"})).Find(&orders)
	//// 查找所有金额大于 1000 且已付款或者已发货的订单

	////28.链式操作+多个立即执行方法
	//var user User3
	//var count int64
	//db3.Debug().Where("name LIKE ?", "w%").Find(&user, "id IN (?)", []int{1, 2, 3}).Count(&count)
	////SELECT * FROM `user3` WHERE name LIKE 'w%' AND id IN (1,2,3) AND `user3`.`deleted_at` IS NULL
	////SELECT count(*) FROM `user3` WHERE name LIKE 'w%' AND id IN (1,2,3) AND `user3`.`deleted_at` IS NULL
}
