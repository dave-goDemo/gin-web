package service

import (
	"context"

	"gin-web.github.com/global"
	"gin-web.github.com/internal/dao"
)

type Service struct {
	ctx context.Context
	dao *dao.Dao
}

func New(ctx context.Context) Service {
	svc := Service{ctx: ctx}
	// GORM v2 自带 WithContext，替代 v1 的 otgorm 插件
	svc.dao = dao.New(global.DBEngine.WithContext(svc.ctx))
	return svc
}
