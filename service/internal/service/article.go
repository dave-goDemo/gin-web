package service

import (
	"gin-web.github.com/internal/dao"
	"gin-web.github.com/internal/model"
	"gin-web.github.com/pkg/app"
)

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

type Article struct {
	ID            uint32
	Title         string
	Desc          string
	Content       string
	CoverImageUrl string
	State         uint8
	Tag           *model.Tag
}

func (svc *Service) GetArticle(param *ArticleRequest) (*Article, error) {
	article, err := svc.dao.GetArticle(param.ID, param.State)
	if err != nil {
		return nil, err
	}
	articleTag, err := svc.dao.GetArticleTagByAID(article.ID)
	if err != nil {
		return nil, err
	}

	tag, err := svc.dao.GetTag(articleTag.TagID, model.STATE_OPEN)
	if err != nil {
		return nil, err
	}

	return &Article{
		ID:            article.ID,
		Title:         article.Title,
		Desc:          article.Desc,
		Content:       article.Content,
		CoverImageUrl: article.CoverImageUrl,
		State:         article.State,
		Tag:           &tag,
	}, nil
}

func (svc *Service) GetArticlerList(param *ArticleListRequest, pager *app.Pager) ([]*Article, int, error) {
	articleCount, err := svc.dao.CountArticleListByTagID(param.TagID, param.State)
	if err != nil {
		return nil, 0, err
	}
	articles, err := svc.dao.GetArticleListByTagID(param.TagID, param.State, pager.Page, pager.PageSize)
	if err != nil {
		return nil, 0, err
	}
	var articleList []*Article
	for _, article := range articles {
		articleList = append(articleList, &Article{
			ID:            article.ArticleID,
			Title:         article.ArticleTitle,
			Desc:          article.ArticleDesc,
			Content:       article.Content,
			CoverImageUrl: article.CoverImageUrl,
			Tag: &model.Tag{
				Model: &model.Model{ID: article.TagID},
				Name:  article.TagName,
			},
		})
	}

	return articleList, articleCount, nil
}

func (svc *Service) CreateArticle(param *CreateArticleRequest) error {
	article, err := svc.dao.CreateArticle(&dao.Article{
		Title:         param.Title,
		Desc:          param.Desc,
		Content:       param.Content,
		CoverImageUrl: param.CoverImageUrl,
		State:         param.State,
		CreatedBy:     param.CreatedBy,
	})

	if err != nil {
		return err
	}

	err = svc.dao.CreateArticleTag(article.ID, param.TagID, param.CreatedBy)
	if err != nil {
		return err
	}
	return nil
}

func (svc *Service) UpdateArticle(param *UpdateArticleRequest) error {
	err := svc.dao.UpdateArticle(&dao.Article{
		ID:            param.ID,
		Title:         param.Title,
		Desc:          param.Desc,
		Content:       param.Content,
		CoverImageUrl: param.CoverImageUrl,
		State:         param.State,
		ModifiedBy:    param.ModifiedBy,
	})

	if err != nil {
		return err
	}

	err = svc.dao.UpdateArticleTag(param.ID, param.TagID, param.ModifiedBy)
	if err != nil {
		return err
	}
	return nil
}

func (svc *Service) DeleteArticle(param *DeleteArticleRequest) error {
	err := svc.dao.DeleteArticle(param.ID)
	if err != nil {
		return err
	}
	err = svc.dao.DeleteArticleTag(param.ID)
	if err != nil {
		return err
	}
	return nil
}
