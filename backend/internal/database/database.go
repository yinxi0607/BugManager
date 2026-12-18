package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"bugmanager/internal/config"
	"bugmanager/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect 根据配置连接数据库并自动迁移表结构
func Connect(cfg *config.Config) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	switch cfg.DBDriver {
	case "sqlite":
		// 本地开发 / 单元测试
		dir := filepath.Dir(cfg.DBName)
		if dir != "." && dir != "" {
			_ = os.MkdirAll(dir, 0o755)
		}
		db, err = gorm.Open(sqlite.Open(cfg.DBName), gormCfg)
	default:
		dsn := fmt.Sprintf(
			"host=%s port=%s dbname=%s user=%s password=%s sslmode=%s TimeZone=Asia/Shanghai",
			cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBUser, cfg.DBPassword, cfg.DBSSLMode,
		)
		db, err = gorm.Open(postgres.Open(dsn), gormCfg)
	}
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	if err := Migrate(db); err != nil {
		return nil, err
	}
	return db, nil
}

// Migrate 自动建表 / 建索引
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.User{},
		&model.Project{},
		&model.ProjectMember{},
		&model.Bug{},
		&model.Comment{},
		&model.Attachment{},
		&model.BugHistory{},
		&model.Notification{},
		&model.ApiKey{},
	); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	// 额外索引
	stmts := []string{
		"CREATE INDEX IF NOT EXISTS idx_bugs_project_id ON bugs(project_id)",
		"CREATE INDEX IF NOT EXISTS idx_bugs_assignee_id ON bugs(assignee_id)",
		"CREATE INDEX IF NOT EXISTS idx_bugs_creator_id ON bugs(creator_id)",
		"CREATE INDEX IF NOT EXISTS idx_bugs_status ON bugs(status)",
		"CREATE INDEX IF NOT EXISTS idx_bugs_created_at ON bugs(created_at)",
		"CREATE INDEX IF NOT EXISTS idx_bugs_updated_at ON bugs(updated_at)",
		"CREATE UNIQUE INDEX IF NOT EXISTS idx_bugs_bug_no ON bugs(bug_no)",
		"CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, read)",
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			log.Printf("创建索引警告: %v", err)
		}
	}
	return nil
}
