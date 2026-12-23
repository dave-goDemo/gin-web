package model

import (
	"fmt"
	"time"

	"gin-web.github.com/global"
	"gin-web.github.com/pkg/setting"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

const (
	STATE_OPEN  = 1
	STATE_CLOSE = 0
)

type Model struct {
	ID         uint32 `gorm:"primary_key" json:"id"`
	CreatedBy  string `json:"created_by"`
	ModifiedBy string `json:"modified_by"`
	CreatedOn  uint32 `json:"created_on"`
	ModifiedOn uint32 `json:"modified_on"`
	DeletedOn  uint32 `json:"deleted_on"`
	IsDel      uint8  `json:"is_del"`
}

func NewDBEngine(databaseSetting *setting.DatabaseSettingS) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=%s&parseTime=%t&loc=Local",
		databaseSetting.UserName,
		databaseSetting.Password,
		databaseSetting.Host,
		databaseSetting.DBName,
		databaseSetting.Charset,
		databaseSetting.ParseTime,
	)

	// debug 模式打印 SQL，release 模式只记录慢查询和错误
	logLevel := logger.Warn
	if global.ServerSetting.RunMode == "debug" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true}, // 等价于 v1 的 SingularTable(true)
		Logger:         logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(databaseSetting.MaxIdleConns)
	sqlDB.SetMaxOpenConns(databaseSetting.MaxOpenConns)

	return db, nil
}

// touchOnCreate 在写入前补齐创建/修改时间戳，替代 v1 的 Create 回调
func touchOnCreate(m *Model) {
	if m == nil {
		return
	}
	now := uint32(time.Now().Unix())
	if m.CreatedOn == 0 {
		m.CreatedOn = now
	}
	if m.ModifiedOn == 0 {
		m.ModifiedOn = now
	}
}

// touchOnUpdate 在更新时补上 modified_on，替代 v1 的 Update 回调
func touchOnUpdate(values interface{}) {
	if m, ok := values.(map[string]interface{}); ok {
		m["modified_on"] = uint32(time.Now().Unix())
	}
}

// softDelete 显式执行软删除，替代 v1 的 delete 回调
func softDelete(db *gorm.DB, model interface{}, query string, args ...interface{}) error {
	return db.Model(model).Where(query, args...).Updates(map[string]interface{}{
		"deleted_on": uint32(time.Now().Unix()),
		"is_del":     1,
	}).Error
}
