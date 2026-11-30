package main

import (
	"fmt"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 学生表
type Student1 struct {
	ID       int
	Name     string     `gorm:"type:varchar(32);not null;unique"`
	Teachers []Teacher1 `gorm:"many2many:teacher_students;"`
}

// 老师表
type Teacher1 struct {
	ID       int
	Name     string
	Students []Student1 `gorm:"many2many:teacher_students;"`
}

var db9 *gorm.DB

func InitDB9() {
	// Data Source Name 的缩写，可以理解为数据库连接配置字符串
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`

	var err error
	db9, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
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
	InitDB9()

	// 创建表，自动迁移
	// GORM 会自动创建中间表 teacher_students
	if err := db9.AutoMigrate(&Student1{}, &Teacher1{}); err != nil {
		zap.L().Fatal("migrate failed", zap.Error(err))
	}

	// 1. 创建学生，同时指定多个老师
	student := Student1{
		Name: "Student 1",
		Teachers: []Teacher1{
			{Name: "John Doe"},
			{Name: "Tom"},
		},
	}

	// 创建学生以及关联的老师
	if err := db9.Debug().Create(&student).Error; err != nil {
		//INSERT INTO `teacher1` (`name`) VALUES ('John Doe'),('Tom') ON DUPLICATE KEY UPDATE `id`=`id`
		//INSERT INTO `teacher_students` (`student1_id`,`teacher1_id`) VALUES (1,1),(1,2) ON DUPLICATE KEY UPDATE `student1_id`=`student1_id`
		// INSERT INTO `student1` (`name`) VALUES ('Student 1')
		zap.L().Fatal("failed to create student", zap.Error(err))
	}

	fmt.Printf("学生创建成功：%+v\n", student)
	//学生创建成功：{ID:1 Name:Student 1 Teachers:[{ID:1 Name:John Doe Students:[]} {ID:2 Name:Tom Students:[]}]}

	// 2. 重新查询学生，并预加载老师信息
	var newStudent Student1

	if err := db9.Debug().Preload("Teachers").First(&newStudent, student.ID).Error; err != nil {
		// SELECT * FROM `teacher_students` WHERE `teacher_students`.`student1_id` = 1
		//SELECT * FROM `teacher1` WHERE `teacher1`.`id` IN (1,2)
		//SELECT * FROM `student1` WHERE `student1`.`id` = 1 ORDER BY `student1`.`id` LIMIT 1
		zap.L().Fatal("failed to get student", zap.Error(err))
	}

	fmt.Printf("查询学生及其老师：%+v\n", newStudent)
	//查询学生及其老师：{ID:1 Name:Student 1 Teachers:[{ID:1 Name:John Doe Students:[]} {ID:2 Name:Tom Students:[]}]}

	// 3. 查询老师，并预加载学生信息
	var teachers []Teacher1

	if err := db9.Debug().Preload("Students").Find(&teachers).Error; err != nil {
		//SELECT * FROM `teacher_students` WHERE `teacher_students`.`teacher1_id` IN (1,2)
		//SELECT * FROM `student1` WHERE `student1`.`id` = 1
		// SELECT * FROM `teacher1`
		zap.L().Fatal("failed to get teachers", zap.Error(err))
	}

	fmt.Println("查询老师及其学生：")

	for _, teacher := range teachers {
		fmt.Printf("%+v\n", teacher)
		//{ID:1 Name:John Doe Students:[{ID:1 Name:Student 1 Teachers:[]}]}
		//{ID:2 Name:Tom Students:[{ID:1 Name:Student 1 Teachers:[]}]}
	}
}
