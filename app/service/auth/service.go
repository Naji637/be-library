package auth

import (
	"be-library/app/helper"
	"be-library/app/service/officer"
	"errors"
	"log"

	"gorm.io/gorm"
)

type Service interface {
	Login(request RequestLogin) (string, ResponseAuth, error)
	Logout(token string) error
	GetMe(id string) (officer.ResponseOfficer, error)
}

type service_ struct {
	repository  Repository
	repoOfficer officer.Repository
	db          *gorm.DB
}

func NewService(repository Repository, repoOfficer officer.Repository, db *gorm.DB) *service_ {
	return &service_{repository, repoOfficer, db}
}

func (s *service_) Login(request RequestLogin) (string, ResponseAuth, error) {
	officer, err := s.repoOfficer.GetOfficerByUsername(request.Username)
	if err != nil || officer.ID == "" {
		return "", ResponseAuth{}, ErrorInvalidUsernamePassword
	}
	checkPassword := helper.CheckPasswordHash(request.Password, officer.Password)
	if !checkPassword {
		return "", ResponseAuth{}, ErrorInvalidUsernamePassword
	}
	helper.DeleteExpiredSession(s.db)
	token, err := helper.CreateSession(s.db, officer.ID)
	if err != nil {
		log.Println(err)
		return "", ResponseAuth{}, err
	}
	return token, ResponseAuth{ID: officer.ID, Name: officer.Name, Username: officer.Username}, nil
}

func (s *service_) Logout(token string) error {
	if token == "" {
		return nil
	}
	return helper.DeleteSession(s.db, token)
}

func (s *service_) GetMe(id string) (officer.ResponseOfficer, error) {
	officer_ := s.repoOfficer.GetMeById(id)
	if officer_.ID == "" {
		return officer.ResponseOfficer{}, errors.New("Officer Tidak Ditemukan")
	}
	return officer_, nil
}
