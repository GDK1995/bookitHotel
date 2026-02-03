package repository

import (
	"bookitHotel/entities"

	"gorm.io/gorm"
)

type RequestRepository interface {
	AddStaffRequest(request entities.StaffRequest) error
	GetAllReq() ([]entities.StaffRequest, error)
	GetPendingReqByHotelId(hotelID int) ([]entities.StaffRequest, error)
	GetPendingReqByID(reqID int) (entities.StaffRequest, error)
	UpdateRequest(updRequest entities.StaffRequest) error
}

type requestRepository struct {
	gormDB *gorm.DB
}

func NewRequestRepository(gormDB *gorm.DB) RequestRepository {
	return &requestRepository{gormDB: gormDB}
}

func (requestRepository *requestRepository) AddStaffRequest(request entities.StaffRequest) error {
	err := requestRepository.gormDB.Create(&request).Error
	if err != nil {
		return err
	}

	return nil
}

func (requestRepository *requestRepository) GetPendingReqByHotelId(hotelID int) ([]entities.StaffRequest, error) {
	var reqs []entities.StaffRequest
	err := requestRepository.gormDB.Where("hotel_id = ?", hotelID).Where("request_status = ?", entities.RequestStatusPending).Find(&reqs).Error
	if err != nil {
		return []entities.StaffRequest{}, err
	}

	return reqs, nil
}

func (requestRepository *requestRepository) GetAllReq() ([]entities.StaffRequest, error) {
	var reqs []entities.StaffRequest
	err := requestRepository.gormDB.Find(&reqs).Error
	if err != nil {
		return []entities.StaffRequest{}, err
	}

	return reqs, nil
}

func (requestRepository *requestRepository) GetPendingReqByID(reqID int) (entities.StaffRequest, error) {
	var req entities.StaffRequest
	err := requestRepository.gormDB.First(&req, reqID).Error
	if err != nil {
		return entities.StaffRequest{}, err
	}

	return req, nil
}

func (requestRepository *requestRepository) UpdateRequest(updRequest entities.StaffRequest) error {
	err := requestRepository.gormDB.Save(&updRequest).Error
	if err != nil {
		return err
	}

	return nil
}
