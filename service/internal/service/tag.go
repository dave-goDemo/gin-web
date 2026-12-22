package service

import (
	"gin-web.github.com/internal/model"
	"gin-web.github.com/pkg/app"
)

type CountTagRequest struct {
	Name  string
	State uint8
}

type TagListRequest struct {
	Name  string
	State uint8
}

type CreateTagRequest struct {
	Name      string
	CreatedBy string
	State     uint8
}

type UpdateTagRequest struct {
	ID         uint32
	Name       string
	State      uint8
	ModifiedBy string
}

type DeleteTagRequest struct {
	ID uint32
}

func (svc *Service) CountTag(param *CountTagRequest) (int, error) {
	return svc.dao.CountTag(param.Name, param.State)
}

func (svc *Service) GetTagList(param *TagListRequest, pager *app.Pager) ([]*model.Tag, error) {
	return svc.dao.GetTagList(param.Name, param.State, pager.Page, pager.PageSize)
}

func (svc *Service) CreateTag(param *CreateTagRequest) error {
	return svc.dao.CreateTag(param.Name, param.State, param.CreatedBy)
}

func (svc *Service) UpdateTag(param *UpdateTagRequest) error {
	return svc.dao.UpdateTag(param.ID, param.Name, param.State, param.ModifiedBy)
}

func (svc *Service) DeleteTag(param *DeleteTagRequest) error {
	return svc.dao.DeleteTag(param.ID)
}
