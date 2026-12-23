package model

import "gorm.io/gorm"

type Auth struct {
	*Model
	AppKey    string `json:"app_key"`
	AppSecret string `json:"app_secret"`
}

func (a Auth) TableName() string {
	return "blog_auth"
}

func (a Auth) Get(db *gorm.DB) (Auth, error) {
	// GORM v2 在未查到记录时不会自动分配嵌入的 *Model，需显式初始化避免调用方 nil panic
	auth := Auth{Model: &Model{}}
	db = db.Where("app_key = ? and app_secret = ? and is_del = ?", a.AppKey, a.AppSecret, a.IsDel)
	err := db.First(&auth).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return auth, err
	}
	return auth, nil
}
