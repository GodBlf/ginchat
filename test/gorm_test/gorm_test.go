package gorm_test

import (
	"ginchat/logs"
	"ginchat/models"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"testing"
)

type User struct {
	gorm.Model        // GORM 提供的基本模型，包含 ID, CreatedAt, UpdatedAt, DeletedAt
	Name       string `gorm:"type:varchar(100);not null"` // 字段标签，可以定义列属性
	Email      string `gorm:"type:varchar(100);uniqueIndex"`
	Age        int
}

func TestGorm(t *testing.T) {
	dsn := "root:asd456@tcp(localhost:3306)/ginchat?charset=utf8mb4&parseTime=True&loc=Local"
	_, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logs.Logger.Error("数据库连接失败",
			zap.Error(err),
		)
		return
	}
	logs.Logger.Info(
		"数据库连接成功",
	)

}

func createUser(db *gorm.DB) {
	users := []User{
		{Name: "Alice", Email: "123", Age: 25},
		{Name: "Bob", Email: "456", Age: 30},
		{Name: "Charlie", Email: "789", Age: 35},
	}
	tx := db.Create(users)
	logs.Logger.Info(
		"插入用户成功",
		zap.Int64("插入的记录数", tx.RowsAffected),
	)
}

func createUserBasic(db *gorm.DB) {
	user := &models.UserBasic{
		Name:          "xiaoming",
		PassWord:      "1234",
		Phone:         "243",
		Email:         "1243@234.fom",
		Identity:      "234",
		ClientPort:    "4",
		LoginTime:     0,
		HeartbeatTime: 0,
		IsLogout:      false,
		DeviceInfo:    "2434",
	}
	db.Create(user)
}
