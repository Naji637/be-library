package officer

import (
	"be-library/app/helper"
	"be-library/app/model"
	"errors"
)

type Service interface {
	CreateOfficer(officer RequestOfficer) error
	GetAllOfficer() []ResponseOfficer
	UpdateOfficer(id string, request RequestUpdateOfficer) error
	DeleteOfficer(id string) error
}

type service_ struct {
	repository Repository
}

func NewService(repository Repository) *service_ {
	return &service_{repository}
}

func (s *service_) CreateOfficer(officer RequestOfficer) error {
	hashPassword, err := helper.HashPassword(officer.Password)
	if err != nil {
		return errors.New("error create officer password")
	}
	err = s.repository.CreateOfficer(&model.Officer{Name: officer.Name, Username: officer.Username, Password: hashPassword})
	return err
}
func (s *service_) GetAllOfficer() []ResponseOfficer {
	officers := s.repository.GetAllOfficer()
	return officers
}
func (s *service_) UpdateOfficer(id string, request RequestUpdateOfficer) error {
	if err := s.repository.UpdateOfficer(id, &model.Officer{Name: request.Name, Username: request.Username}); err == nil {
		return nil
	}
	return errors.New("error update officer")
}
func (s *service_) DeleteOfficer(id string) error {
	if err := s.repository.DeleteOfficer(id); err == nil {
		return nil
	}
	return errors.New("error delete officer")
}
func (s *service_) UpdatePassword(id string, request RequestUpdatePassword) error {
	officer := s.repository.GetOfficerById(id)
	if officer.ID == "" {
		return errors.New("officer not found")
	}
	statusCheck := helper.CheckPasswordHash(request.OldPassword, officer.Password)
	if !statusCheck {
		return errors.New("password lama salah")
	}
	newHashPass, err := helper.HashPassword(request.NewPassword)
	if err != nil {
		return errors.New("error create officer password")
	}
	return s.repository.UpdatePassword(id, newHashPass)
}
