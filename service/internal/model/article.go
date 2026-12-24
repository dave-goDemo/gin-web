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

// ArticleBrief 是文章表分页查询的轻量投影，只取业务拼装所需的列，
// 避免依赖 Article 中 *Model 嵌入指针的扫描行为。
type ArticleBrief struct {
	ID            uint32 // 文章主键 id
	Title         string // 标题
	Desc          string // 简介
	CoverImageUrl string // 封面图地址
	Content       string // 正文
}

// List 按 state/is_del 分页查询文章表；tagID > 0 时用子查询限定在该标签关联的文章内。
// 分页以文章为单位（ORDER BY id DESC），不受关联表行数影响；标签补齐由 service 层负责。
// db: GORM 数据库连接；tagID: 标签过滤条件（0 表示不过滤）；
// pageOffset: 分页偏移量 (page-1)*pageSize；pageSize: 每页条数；
// 返回 []ArticleBrief（按文章 id 倒序）与查询错误。
func (a Article) List(db *gorm.DB, tagID uint32, pageOffset, pageSize int) ([]ArticleBrief, error) {
	// 指定查询文章表 blog_article
	query := db.Table(Article{}.TableName()).
		// 只选业务拼装所需的 5 列；desc 是 MySQL 保留字，必须加反引号
		Select("`id`, `title`, `cover_image_url`, `content`").
		// 按调用方传入的 state 过滤，并排除软删文章
		Where("state = ? and is_del = ?", a.State, 0)
	if tagID > 0 { // 只有传了具体标签 ID 才追加标签过滤；tagID=0 表示查全部文章
		// 复用 ArticleTag 的子查询构造器（不拉全量 ID 进内存，避免大 IN 参数）
		query = query.Where("id IN (?)", ArticleTag{}.ArticleIDSubQuery(db, tagID)) // 用子查询限定文章范围，天然去重，与 CountByTagID 口径一致
	} // 标签过滤条件追加完毕
	query = query.Order("id DESC")       // 固定按文章 id 倒序，保证多页之间顺序稳定
	if pageOffset >= 0 && pageSize > 0 { // 仅在分页参数有效时应用 LIMIT/OFFSET
		query = query.Offset(pageOffset).Limit(pageSize) // 跳过前 pageOffset 条，最多取 pageSize 条
	} // 否则返回全部符合条件的文章
	var articles []ArticleBrief                         // 承接本页文章查询结果
	if err := query.Find(&articles).Error; err != nil { // 执行文章表 SQL 并扫描到投影切片；取 err 判断是否失败
		return nil, err // 文章表查询失败，直接向上返回错误
	} // 单表查询结束
	return articles, nil // 返回本页文章（可能为空，由 service 层决定短路）
} // List 结束

// CountByTagID 按文章数统计（tagID > 0 时用子查询去重，避免 JOIN 放大计数）。
// 与 List 共用 state/is_del/tagID 筛选口径，保证分页总数与列表一致。
func (a Article) CountByTagID(db *gorm.DB, tagID uint32) (int, error) {
	var count int64 // GORM v2 的 Count 要求 *int64 接收结果
	// 指定统计文章表 blog_article
	query := db.Table(Article{}.TableName()).
		// 与列表一致的 state 与软删过滤
		Where("state = ? and is_del = ?", a.State, 0)
	if tagID > 0 { // 传了具体标签 ID 时，统计需限定在该标签关联的文章内
		// 复用与 List 相同的关联表子查询，天然去重（一篇多标签只算一次）
		query = query.Where("id IN (?)", ArticleTag{}.ArticleIDSubQuery(db, tagID)) // 保证总数与列表的筛选口径一致
	} // tagID=0 时直接统计全表符合条件的文章数
	if err := query.Count(&count).Error; err != nil { // 执行 count(*) 查询；取 err 判断是否失败
		return 0, err // 统计失败，返回 0 和错误，由上层中断请求
	} // 统计成功
	return int(count), nil // 转为 int 返回总数，错误为 nil
} // CountByTagID 结束
