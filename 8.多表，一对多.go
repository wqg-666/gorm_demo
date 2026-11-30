package main

import (
	"fmt"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Student struct {
	ID        int
	Name      string `gorm:"type:varchar(32);not null;unique"`
	TeacherID int
}

type Teacher struct {
	ID      int
	Name    string
	Student []Student
}

var db8 *gorm.DB

func InitDB8() {
	dsn := `root:123456@tcp(127.0.0.1:3306)/gorm_test?charset=utf8mb4&parseTime=True&loc=Local`

	var err error
	db8, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		zap.L().Fatal("failed to connect database", zap.Error(err))
	}

	zap.L().Info("database connected")
}

func main() {
	// 初始化日志
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)
	defer logger.Sync()

	// 连接数据库
	InitDB8()

	// 自动迁移，创建表
	if err := db8.AutoMigrate(&Teacher{}, &Student{}); err != nil {
		zap.L().Fatal("migrate failed", zap.Error(err))
	}

	// 1. 先创建老师
	teacher := Teacher{
		Name: "张老师",
	}

	if err := db8.Create(&teacher).Error; err != nil {
		zap.L().Fatal("failed to create teacher", zap.Error(err))
	}

	fmt.Printf("老师创建成功：%+v\n", teacher)
	//老师创建成功：{ID:1 Name:张老师 Student:[]}

	// 2. 创建学生，指定 TeacherID
	student1 := Student{
		Name:      "小王",
		TeacherID: teacher.ID,
	}

	student2 := Student{
		Name:      "小李",
		TeacherID: teacher.ID,
	}

	if err := db8.Create(&student1).Error; err != nil {
		zap.L().Fatal("failed to create student", zap.Error(err))
	}

	if err := db8.Create(&student2).Error; err != nil {
		zap.L().Fatal("failed to create student", zap.Error(err))
	}

	fmt.Printf("学生创建成功：%+v\n", student1)
	fmt.Printf("学生创建成功：%+v\n", student2)
	//学生创建成功：{ID:1 Name:小王 TeacherID:1}
	//学生创建成功：{ID:2 Name:小李 TeacherID:1}

	// 3. 查询老师，并预加载学生信息
	var teachers []Teacher

	if err := db8.Debug().Preload("Student").Find(&teachers).Error; err != nil {
		//SELECT * FROM `teachers`
		//SELECT * FROM `students` WHERE `students`.`teacher_id` = 1
		//把查询得到学生放入老师对应的Student切片中
		zap.L().Fatal("failed to get teacher", zap.Error(err))
	}

	// 4. 输出老师及其关联的学生
	for _, t := range teachers {
		fmt.Printf("老师信息：%+v\n", t)
		//老师信息：{ID:1 Name:张老师 Student:[{ID:1 Name:小王 TeacherID:1} {ID:2 Name:小李 TeacherID:1}]}
	}
}
