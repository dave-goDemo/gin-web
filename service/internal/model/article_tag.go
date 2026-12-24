package model

import "gorm.io/gorm"

type ArticleTag struct {
	*Model
	TagID     uint32 `json:"tag_id"`
	ArticleID uint32 `json:"article_id"`
}

func (a ArticleTag) TableName() string {
	return "blog_article_tag"
}

// ArticleTagBrief 是关联表的两列投影，供 service 层按文章批量补齐标签关系。
type ArticleTagBrief struct {
	ArticleID uint32 // 关联的文章 ID，来自 blog_article_tag.article_id
	TagID     uint32 // 关联的标签 ID，来自 blog_article_tag.tag_id
}

func (a ArticleTag) GetByAID(db *gorm.DB) (ArticleTag, error) {
	articleTag := ArticleTag{Model: &Model{}}
	err := db.Where("article_id = ? and is_del = ?", a.ArticleID, 0).First(&articleTag).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return articleTag, err
	}
	return articleTag, nil
}

func (a ArticleTag) ListByTID(db *gorm.DB) ([]*ArticleTag, error) {
	var articleTags []*ArticleTag
	if err := db.Where("tag_id = ? and is_del = ?", a.TagID, 0).Find(&articleTags).Error; err != nil {
		return nil, err
	}
	return articleTags, nil
}

// ListByAIDs 按本页文章 ID 批量查询有效关联，只取 article_id/tag_id 两列。
// IN 长度等于本页文章数，一次查完所有关联，避免逐篇查询的 N+1。
func (a ArticleTag) ListByAIDs(db *gorm.DB, articleIDs []uint32) ([]ArticleTagBrief, error) {
	var articleTags []ArticleTagBrief // 承接两列投影结果
	// 指定查询关联表 blog_article_tag，只选 article_id/tag_id 两列，
	// 限定本页文章（IN 长度=本页条数）且排除软删关联
	if err := db.Table(ArticleTag{}.TableName()).
		Select("article_id, tag_id").
		Where("article_id IN ? and is_del = ?", articleIDs, 0).
		Find(&articleTags).Error; err != nil { // 执行批量关联查询；取 err 判断是否失败
		return nil, err // 关联表查询失败，直接向上返回错误
	} // 单表查询结束
	return articleTags, nil // 返回本页文章的全部有效关联（无关联的文章在此无记录）
} // ListByAIDs 结束

// ArticleIDSubQuery 只构造「指定标签关联的有效文章 ID」子查询，不执行 SQL。
// 供 Article.List / Article.CountByTagID 以 id IN (?) 方式复用，保证两处筛选口径一致；
// blog_article_tag 的表名、列名与软删规则只在本文件维护。
func (a ArticleTag) ArticleIDSubQuery(db *gorm.DB, tagID uint32) *gorm.DB {
	// 指定查询关联表 blog_article_tag，只取 article_id 一列，
	// 限定该标签且排除软删关联；返回未执行的 *gorm.DB 供外层 IN 子查询使用
	return db.Table(ArticleTag{}.TableName()).
		Select("article_id").
		Where("tag_id = ? and is_del = ?", tagID, 0)
} // ArticleIDSubQuery 结束

func (a ArticleTag) Create(db *gorm.DB) error {
	touchOnCreate(a.Model)
	if err := db.Create(&a).Error; err != nil {
		return err
	}
	return nil
}

func (a ArticleTag) UpdateOne(db *gorm.DB, value interface{}) error {
	touchOnUpdate(value)
	// v2 的 Update 只接受单列，批量字段必须用 Updates
	if err := db.Model(a).Where("article_id = ? and is_del = ?", a.ArticleID, 0).Updates(value).Error; err != nil {
		return err
	}
	return nil
}

func (a ArticleTag) Delete(db *gorm.DB) error {
	return softDelete(db, a, "article_id = ? and is_del = ?", a.ArticleID, 0)
}
