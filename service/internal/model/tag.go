package model

import (
	"gorm.io/gorm"
)

type Tag struct {
	*Model
	Name  string `json:"name"`
	State uint8  `json:"state"`
}

func (t Tag) TableName() string {
	return "blog_tag"
}

func (t Tag) Count(db *gorm.DB) (int, error) {
	var count int64 // GORM v2 的 Count 要求 *int64
	if t.Name != "" {
		db = db.Where("name = ?", t.Name)
	}

	db = db.Where("state = ?", t.State)
	if err := db.Model(&t).Where("is_del = ?", 0).Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

func (t Tag) List(db *gorm.DB, pageOffset, pageSize int) ([]*Tag, error) {
	var tags []*Tag
	var err error
	if pageOffset >= 0 && pageSize > 0 {
		db = db.Offset(pageOffset).Limit(pageSize)
	}

	if t.Name != "" {
		db = db.Where("name = ?", t.Name)
	}

	db = db.Where("state = ?", t.State)
	if err = db.Where("is_del = ?", 0).Find(&tags).Error; err != nil {
		return nil, err
	}
	return tags, nil
}

func (t Tag) ListByTagIDs(db *gorm.DB, ids []uint32) ([]*Tag, error) {
	var tags []*Tag
	db = db.Where("state = ? and is_del = ?", t.State, 0)
	err := db.Where("id IN ?", ids).Find(&tags).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return tags, nil
}

// TagBrief 是标签表的两列投影，供 service 层按标签 ID 批量补齐标签名称。
type TagBrief struct {
	ID   uint32 // 标签主键 id
	Name string // 标签名称
}

// ListByIDs 按去重后的标签 ID 批量查有效标签，只取 id/name 两列。
// 仅排除软删标签，与文章列表原有口径一致（不额外过滤 state）。
func (t Tag) ListByIDs(db *gorm.DB, ids []uint32) ([]TagBrief, error) {
	var tags []TagBrief // 承接两列投影结果
	// 指定查询标签表 blog_tag，只选 id/name 两列，
	// 限定待查标签并排除软删标签
	if err := db.Table(Tag{}.TableName()).
		Select("id, name").
		Where("id IN ? and is_del = ?", ids, 0).
		Find(&tags).Error; err != nil { // 执行批量标签查询；取 err 判断是否失败
		return nil, err // 标签表查询失败，直接向上返回错误
	} // 单表查询结束
	return tags, nil // 返回有效标签列表（软删标签不在其中）
} // ListByIDs 结束

func (t Tag) Get(db *gorm.DB) (Tag, error) {
	tag := Tag{Model: &Model{}}
	err := db.Where("id = ? and is_del = ? and state = ?", t.ID, 0, t.State).First(&tag).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return tag, err
	}
	return tag, nil
}

func (t Tag) Create(db *gorm.DB) error {
	touchOnCreate(t.Model)
	return db.Create(&t).Error
}

func (t Tag) Update(db *gorm.DB, values interface{}) error {
	touchOnUpdate(values)
	return db.Model(&t).Where("id = ? and is_del = ?", t.ID, 0).Updates(values).Error
}

func (t Tag) Delete(db *gorm.DB) error {
	return softDelete(db, &t, "id = ? and is_del = ?", t.ID, 0)
}
