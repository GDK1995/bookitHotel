package services

import (
	"bookitHotel/entities"
	"bookitHotel/entitiesDTO"
	"bookitHotel/repository"
	"fmt"
)

type RequestService interface {
	AddStaffRequestS(staffReq entities.StaffRequest) error
	GetAllReq() ([]entities.StaffRequest, error)
	GetPendingReqByHotelIdS(hotelID int) ([]entities.StaffRequest, error)
	UpdateRequestS(updRequest entitiesDTO.RequestDTO) error
}

type requestService struct {
	requestRepository repository.RequestRepository
	eventService      EventStaffRService
}

func NewRequestService(requestRepository repository.RequestRepository, eventService EventStaffRService) RequestService {
	return &requestService{requestRepository: requestRepository, eventService: eventService}
}

func (requestService *requestService) AddStaffRequestS(staffReq entities.StaffRequest) error {
	fmt.Println("staffReq", staffReq)
	err := requestService.requestRepository.AddStaffRequest(staffReq)
	if err != nil {
		return err
	}

	return nil
}

func (requestService *requestService) GetAllReq() ([]entities.StaffRequest, error) {
	reqs, err := requestService.requestRepository.GetAllReq()
	if err != nil {
		return nil, err
	}

	return reqs, nil
}

func (requestService *requestService) GetPendingReqByHotelIdS(hotelID int) ([]entities.StaffRequest, error) {
	reqs, err := requestService.requestRepository.GetPendingReqByHotelId(hotelID)
	if err != nil {
		return nil, err
	}

	return reqs, nil
}

func (requestService *requestService) UpdateRequestS(updRequest entitiesDTO.RequestDTO) error {
	req, err := requestService.requestRepository.GetPendingReqByID(updRequest.ID)
	if err != nil {
		return err
	}

	if updRequest.RequestStatus != "" && req.RequestStatus != updRequest.RequestStatus {
		req.RequestStatus = updRequest.RequestStatus
	}

	errTwo := requestService.requestRepository.UpdateRequest(req)
	if errTwo != nil {
		return errTwo
	}

	reqRes := entitiesDTO.RequestResDTO{
		HotelID:       req.HotelID,
		UserID:        req.UserID,
		JobPosition:   req.JobPosition,
		RequestStatus: req.RequestStatus,
	}

	errThree := requestService.eventService.PublishJoinStaff(reqRes)
	if errThree != nil {
		return errThree
	}

	return nil
}
