package model

import "gorm.io/gorm"

type Article struct {
	*Model
	Title         string `json:"title"`
	Desc          string `json:"desc"`
	Content       string `json:"content"`
	CoverImageUrl string `json:"cover_image_url"`
	State         uint8  `json:"state"`
}

func (a Article) TableName() string {
	return "blog_article"
}

func (a Article) Create(db *gorm.DB) (*Article, error) {
	touchOnCreate(a.Model)
	if err := db.Create(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (a Article) Update(db *gorm.DB, values interface{}) error {
	touchOnUpdate(values)
	if err := db.Model(&a).Where("id = ? and is_del = ?", a.ID, 0).Updates(values).Error; err != nil {
		return err
	}
	return nil
}

func (a Article) Get(db *gorm.DB) (Article, error) {
	article := Article{Model: &Model{}}
	db = db.Where("id = ? and is_del = ?", a.ID, 0)
	err := db.First(&article).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return article, err
	}
	return article, nil
}

func (a Article) Delete(db *gorm.DB) error {
	return softDelete(db, &a, "id = ? and is_del = ?", a.ID, 0)
}

type ArticleRow struct {
	ArticleID     uint32
	TagID         uint32
	TagName       string
	ArticleTitle  string
	ArticleDesc   string
	CoverImageUrl string
	Content       string
}

func (a Article) ListByTagID(db *gorm.DB, tagID uint32, pageOffset, pageSize int) ([]*ArticleRow, error) {
	fields := []string{"ar.id AS article_id", "ar.title AS article_title", "ar.desc AS article_desc", "ar.cover_image_url", "ar.content"}
	fields = append(fields, []string{"COALESCE(t.id, 0) AS tag_id", "COALESCE(t.name, '') AS tag_name"}...)

	if pageOffset >= 0 && pageSize > 0 {
		db = db.Offset(pageOffset).Limit(pageSize)
	}
	// 从文章表驱动，保证不传 tag_id（tagID=0）时也能列出所有文章。
	query := db.Select(fields).Table(Article{}.TableName()+" AS ar").
		Joins("LEFT JOIN `"+ArticleTag{}.TableName()+"` AS at ON at.article_id = ar.id AND at.is_del = 0").
		Joins("LEFT JOIN `"+Tag{}.TableName()+"` AS t ON at.tag_id = t.id").
		Where("ar.state = ? AND ar.is_del = ?", a.State, 0)
	if tagID > 0 {
		query = query.Where("at.`tag_id` = ?", tagID)
	}
	rows, err := query.Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []*ArticleRow
	for rows.Next() {
		r := &ArticleRow{}
		if err := rows.Scan(&r.ArticleID, &r.ArticleTitle, &r.ArticleDesc, &r.CoverImageUrl, &r.Content, &r.TagID, &r.TagName); err != nil {
			return nil, err
		}

		articles = append(articles, r)
	}

	return articles, nil
}

func (a Article) CountByTagID(db *gorm.DB, tagID uint32) (int, error) {
	var count int64 // GORM v2 的 Count 要求 *int64
	query := db.Table(Article{}.TableName()+" AS ar").
		Joins("LEFT JOIN `"+ArticleTag{}.TableName()+"` AS at ON at.article_id = ar.id AND at.is_del = 0").
		Joins("LEFT JOIN `"+Tag{}.TableName()+"` AS t ON at.tag_id = t.id").
		Where("ar.state = ? AND ar.is_del = ?", a.State, 0)
	if tagID > 0 {
		query = query.Where("at.`tag_id` = ?", tagID)
	}
	err := query.Count(&count).Error
	if err != nil {
		return 0, err
	}

	return int(count), nil
}
