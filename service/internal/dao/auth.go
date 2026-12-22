package dao

import "gin-web.github.com/internal/model"

func (d *Dao) GetAuth(appKey, appSecret string) (model.Auth, error) {
	auth := model.Auth{Model: &model.Model{}, AppKey: appKey, AppSecret: appSecret}
	return auth.Get(d.engine)
}
