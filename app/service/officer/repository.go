package officer

import (
	"be-library/app/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateOfficer(officer *model.Officer) error
	GetAllOfficer() []ResponseOfficer
	UpdateOfficer(id string, officer *model.Officer) error
	DeleteOfficer(id string) error
	UpdatePassword(id, newPass string) error
	GetOfficerById(id string) model.Officer
	GetOfficerByUsername(username string) (model.Officer, error)
	GetMeById(id string) ResponseOfficer
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *repository {
	return &repository{db}
}

func (r *repository) CreateOfficer(officer *model.Officer) error {
	err := r.db.Create(officer).Error
	return err
}

func (r *repository) GetAllOfficer() []ResponseOfficer {
	var officers []ResponseOfficer
	r.db.Find(&officers)
	return officers
}

func (r *repository) UpdateOfficer(id string, officer *model.Officer) error {
	return r.db.Model(&model.Officer{}).Where("id=?", id).Updates(map[string]interface{}{"name": officer.Name, "username": officer.Username}).Error
}
func (r *repository) DeleteOfficer(id string) error {
	return r.db.Where("id=?", id).Delete(&model.Officer{}).Error
}
func (r *repository) UpdatePassword(id, newPass string) error {
	return r.db.Model(&model.Officer{}).Where("id=?", id).Updates(map[string]interface{}{"password": newPass}).Error
}
func (r *repository) GetOfficerById(id string) model.Officer {
	var officer model.Officer
	r.db.Where("id=?", id).Find(&officer)
	return officer
}
func (r *repository) GetOfficerByUsername(username string) (model.Officer, error) {
	var officer model.Officer
	err := r.db.Where("username=?", username).Find(&officer).Error
	return officer, err
}
func (r *repository) GetMeById(id string) ResponseOfficer {
	var officer ResponseOfficer
	r.db.Where("id=?", id).Find(&officer)
	return officer
}
