package service

type ArticleRequest struct {
	ID    uint32
	State uint8
}
type ArticleListRequest struct {
	TagID uint32
	State uint8
}

type CreateArticleRequest struct {
	TagID         uint32
	Title         string
	Desc          string
	Content       string
	CoverImageUrl string
	State         uint8
}

type UpdateArticleRequest struct {
	ID uint32
}
