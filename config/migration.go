package config

import (
	"go-tiny-server/model"

	"gorm.io/gorm"
)

// AutoMigrate 自动迁移所有数据库表
func AutoMigrate(db *gorm.DB) error {
	// 在这里添加所有需要迁移的模型
	return db.AutoMigrate(
		&model.Todo{},
		&model.BatchTask{},
		&model.BatchTaskItem{},
	)
}

// DropAllTables 删除所有表（仅用于开发环境）
func DropAllTables(db *gorm.DB) error {
	// 注意：这个函数仅用于开发环境，生产环境请勿使用
	return db.Migrator().DropTable(
		&model.BatchTaskItem{},
		&model.BatchTask{},
		&model.Todo{},
	)
}
