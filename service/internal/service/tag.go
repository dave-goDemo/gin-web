package service

import (
	"gin-web.github.com/internal/dto"
	"gin-web.github.com/internal/model"
	"gin-web.github.com/pkg/app"
)

func (svc *Service) CountTag(param *dto.CountTagRequest) (int, error) {
	return svc.dao.CountTag(param.Name, param.State)
}

func (svc *Service) GetTagList(param *dto.TagListRequest, pager *app.Pager) ([]*model.Tag, error) {
	return svc.dao.GetTagList(param.Name, param.State, pager.Page, pager.PageSize)
}

func (svc *Service) CreateTag(param *dto.CreateTagRequest) error {
	return svc.dao.CreateTag(param.Name, param.State, param.CreatedBy)
}

func (svc *Service) UpdateTag(param *dto.UpdateTagRequest) error {
	return svc.dao.UpdateTag(param.ID, param.Name, param.State, param.ModifiedBy)
}

func (svc *Service) DeleteTag(param *dto.DeleteTagRequest) error {
	return svc.dao.DeleteTag(param.ID)
}
