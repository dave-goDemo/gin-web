package model

import "github.com/jinzhu/gorm"

type ArticleTag struct {
	*Model
	TagID     uint32 `json:"tag_id"`
	ArticleID uint32 `json:"article_id"`
}

func (a ArticleTag) TableName() string {
	return "blog_article_tag"
}

func (a ArticleTag) GetByAID(db *gorm.DB) (ArticleTag, error) {
	var articleTag ArticleTag
	err := db.Where("article_id = ? and is_del = ?", a.ArticleID, a.IsDel).First(&articleTag).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return articleTag, err
	}
	return articleTag, nil
}

func (a ArticleTag) ListByTID(db *gorm.DB, tagID uint32) ([]*ArticleTag, error) {
	var articleTags []*ArticleTag
	if err := db.Where("tag_id  = ? abd is_del = ? ", a.TagID, 0).Find(&articleTags).Error; err != nil {
		return nil, err
	}
	return articleTags, nil
}

func (a ArticleTag) ListByAIDs(db *gorm.DB, articleIDs []uint32) ([]*ArticleTag, error) {
	var articleTags []*ArticleTag
	err := db.Where("article_id in (?) and is_del = ?", articleIDs, 0).Find(&articleTags).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return articleTags, nil
}

func (a ArticleTag) Create(db *gorm.DB) error {
	if err := db.Create(&a).Error; err != nil {
		return err
	}
	return nil
}

func (a ArticleTag) UpdateOne(db *gorm.DB, value interface{}) error {
	if err := db.Model(a).Where("article_id = ? and is_del = ?", a.ArticleID, 0).Update(value).Error; err != nil {
		return err
	}
	return nil
}

func (a ArticleTag) Delete(db *gorm.DB) error {
	if err := db.Where("id = ? and is_del = ?", a.Model.ID, 0).Delete(a).Error; err != nil {
		return err
	}
	return nil
}

func (a ArticleTag) DeleteOnd(db *gorm.DB) error {
	if err := db.Where("article_id = ? and is_del = ?", a.ArticleID, 0).Delete(a).Error; err != nil {
		return err
	}
	return nil
}
