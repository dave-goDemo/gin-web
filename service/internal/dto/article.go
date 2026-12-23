package dto

import "gin-web.github.com/internal/model"

// 文章相关请求参数
type ArticleRequest struct {
	ID    uint32 `form:"-"`
	State uint8  `form:"state"`
}

type ArticleListRequest struct {
	TagID uint32 `form:"tag_id"`
	State uint8  `form:"state"`
}

type CreateArticleRequest struct {
	TagID         uint32 `form:"tag_id"`
	Title         string `form:"title"`
	Desc          string `form:"desc"`
	Content       string `form:"content"`
	CoverImageUrl string `form:"cover_image_url"`
	CreatedBy     string `form:"created_by"`
	State         uint8  `form:"state"`
}

type UpdateArticleRequest struct {
	ID            uint32 `form:"-"`
	TagID         uint32 `form:"tag_id"`
	Title         string `form:"title"`
	Desc          string `form:"desc"`
	Content       string `form:"content"`
	CoverImageUrl string `form:"cover_image_url"`
	ModifiedBy    string `form:"modified_by"`
	State         uint8  `form:"state"`
}

type DeleteArticleRequest struct {
	ID uint32 `form:"-"`
}

// Article 文章响应数据
type Article struct {
	ID            uint32
	Title         string
	Desc          string
	Content       string
	CoverImageUrl string
	State         uint8
	Tag           *model.Tag
}
