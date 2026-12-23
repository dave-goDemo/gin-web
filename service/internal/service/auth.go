package service

import (
	"errors"

	"gin-web.github.com/internal/dto"
)

func (svc *Service) CheckAuth(param *dto.AuthRequest) error {
	auth, err := svc.dao.GetAuth(
		param.AppKey,
		param.AppSecret,
	)

	if err != nil {
		return err
	}

	if auth.ID > 0 {
		return nil
	}

	return errors.New("auth info does not exist.")
}
