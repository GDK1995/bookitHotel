package services

import (
	"bookitHotel/entities"
	"bookitHotel/entitiesDTO"
	"bookitHotel/mappers"
	"bookitHotel/repository"
	"fmt"
	"mime/multipart"
)

type HotelService interface {
	AddHotelS(hotelDTO entitiesDTO.HotelDTO) error
	AddHotelPhoto(hotelId int, hotelPhoto []*multipart.FileHeader) error
	GetHotelS() ([]entitiesDTO.HotelSDTO, error)
	GetHotelByIdS(hotelId int) (entitiesDTO.HotelSDTO, error)
	DeleteHotelS(hotelId int) error
	UpdateHotelS(updHotel entities.Hotel) error
	GetPhotoOfHotel(hotelId int) ([]entities.HotelPhoto, error)
	DeleteHotelPhotoByHotelIDS(hotelID int) error
	DeleteHotelPhotoS(photoIds entitiesDTO.HotelPhotosDeleteDTO) error
}

type hotelService struct {
	hotelRepository       repository.HotelRepository
	eventRoomDService     RoomDService
	eventRoomCountService RoomCountService
}

func NewHotelService(hotelRepository repository.HotelRepository, eventRoomDService RoomDService, eventRoomCountService RoomCountService) HotelService {
	return &hotelService{hotelRepository: hotelRepository, eventRoomDService: eventRoomDService, eventRoomCountService: eventRoomCountService}
}

func (hotelService *hotelService) AddHotelS(hotelDTO entitiesDTO.HotelDTO) error {
	hotel := entities.Hotel{
		Name:          hotelDTO.Name,
		Description:   hotelDTO.Description,
		Address:       hotelDTO.Address,
		Phone:         hotelDTO.Phone,
		RoomCount:     hotelDTO.RoomCount,
		Owner:         hotelDTO.Owner,
		Rate:          hotelDTO.Rate,
		RateCount:     hotelDTO.RateCount,
		CountryID:     hotelDTO.CountryID,
		CityID:        hotelDTO.CityID,
		CheckInStart:  hotelDTO.CheckInStart,
		CheckInEnd:    hotelDTO.CheckInEnd,
		CheckOutStart: hotelDTO.CheckOutStart,
		CheckOutEnd:   hotelDTO.CheckOutEnd,
	}

	hotelId, err := hotelService.hotelRepository.AddHotel(hotel)
	if err != nil {
		return err
	}

	errTwo := hotelService.AddHotelPhoto(hotelId, hotelDTO.Url)
	if errTwo != nil {
		return errTwo
	}

	roomCountDTO := entitiesDTO.RoomCountDTO{
		HotelID:   hotelId,
		RoomCount: hotel.RoomCount,
	}

	errThree := hotelService.eventRoomCountService.PublishRoomCountEvent(roomCountDTO)
	if errThree != nil {
		return errThree
	}

	return nil
}

func (hotelService *hotelService) GetHotelS() ([]entitiesDTO.HotelSDTO, error) {
	hotels, err := hotelService.hotelRepository.GetAllHotels()
	if err != nil {
		return []entitiesDTO.HotelSDTO{}, err
	}

	hotelSDTO := mappers.MapHotelToHotelSDTO(hotels)

	return hotelSDTO, nil
}

func (hotelService *hotelService) GetHotelByIdS(hotelId int) (entitiesDTO.HotelSDTO, error) {
	hotel, err := hotelService.hotelRepository.GetHotelById(hotelId)
	if err != nil {
		return entitiesDTO.HotelSDTO{}, err
	}

	hotelSDto := mappers.MapHotelToHotelDTO(hotel)

	return hotelSDto, nil
}

func (hotelService *hotelService) DeleteHotelS(hotelId int) error {
	err := hotelService.hotelRepository.DeleteHotel(hotelId)
	if err != nil {
		return err
	}

	errTwo := hotelService.DeleteHotelPhotoByHotelIDS(hotelId)
	if errTwo != nil {
		return errTwo
	}

	hotelID := entitiesDTO.HotelIDs{
		ID: hotelId,
	}

	errThree := hotelService.eventRoomDService.PublishRoomDeleteEvent(hotelID)
	if errThree != nil {
		return errThree
	}

	return nil
}

func (hotelService *hotelService) UpdateHotelS(updHotel entities.Hotel) error {
	hotel, err := hotelService.hotelRepository.GetHotelById(updHotel.ID)
	if err != nil {
		return err
	}

	if updHotel.Name != "" && hotel.Name != updHotel.Name {
		hotel.Name = updHotel.Name
	}
	if updHotel.Description != "" && hotel.Description != updHotel.Description {
		hotel.Description = updHotel.Description
	}
	if updHotel.Address != "" && hotel.Address != updHotel.Address {
		hotel.Address = updHotel.Address
	}
	if updHotel.Phone != "" && hotel.Phone != updHotel.Phone {
		hotel.Phone = updHotel.Phone
	}
	if updHotel.RoomCount != 0 && hotel.RoomCount != updHotel.RoomCount {
		hotel.RoomCount = updHotel.RoomCount
	}
	if updHotel.Owner != 0 && hotel.Owner != updHotel.Owner {
		hotel.Owner = updHotel.Owner
	}
	if updHotel.CountryID != 0 && hotel.CountryID != updHotel.CountryID {
		hotel.CountryID = updHotel.CountryID
	}
	if updHotel.CityID != 0 && hotel.CityID != updHotel.CityID {
		hotel.CityID = updHotel.CityID
	}
	if !updHotel.CheckInStart.IsZero() && hotel.CheckInStart != updHotel.CheckInStart {
		hotel.CheckInStart = updHotel.CheckInStart
	}
	if !updHotel.CheckInEnd.IsZero() && hotel.CheckInEnd != updHotel.CheckInEnd {
		hotel.CheckInEnd = updHotel.CheckInEnd
	}
	if !updHotel.CheckOutStart.IsZero() && hotel.CheckOutStart != updHotel.CheckOutStart {
		hotel.CheckOutStart = updHotel.CheckOutStart
	}
	if !updHotel.CheckOutEnd.IsZero() && hotel.CheckOutEnd != updHotel.CheckOutEnd {
		hotel.CheckOutEnd = updHotel.CheckOutEnd
	}

	errTwo := hotelService.hotelRepository.UpdateHotel(hotel)
	if errTwo != nil {
		return errTwo
	}

	return nil
}

func (hotelService *hotelService) DeleteHotelPhotoS(photoIds entitiesDTO.HotelPhotosDeleteDTO) error {
	for _, photoId := range photoIds.PhotoId {
		err := hotelService.hotelRepository.DeleteHotelPhoto(photoId)
		if err != nil {
			return err
		}
	}

	return nil
}

func (hotelService *hotelService) DeleteHotelPhotoByHotelIDS(hotelID int) error {
	err := hotelService.hotelRepository.DeleteHotelPhotoByHotelID(hotelID)
	if err != nil {
		return err
	}

	return nil
}

func (hotelService *hotelService) GetPhotoOfHotel(hotelId int) ([]entities.HotelPhoto, error) {
	hotelPhotos, err := hotelService.hotelRepository.GetPhotoByHotelId(hotelId)
	if err != nil {
		return nil, err
	}

	return hotelPhotos, nil
}

func (hotelService *hotelService) AddHotelPhoto(hotelId int, hotelPhoto []*multipart.FileHeader) error {
	_, errFour := hotelService.hotelRepository.GetHotelById(hotelId)
	if errFour != nil {
		return errFour
	}

	photoUpload := NewUploadPhotoService("/app/uploads")

	for _, header := range hotelPhoto {
		file, err := header.Open()
		if err != nil {
			return err
		}

		url, errTwo := photoUpload.SaveFile(file, header)
		file.Close()

		if errTwo != nil {
			return errTwo
		}

		fmt.Println("url", url)

		hotelPhoto := entities.HotelPhoto{
			HotelId: hotelId,
			Url:     url,
		}

		errThree := hotelService.hotelRepository.AddHotelPhoto(hotelPhoto)
		if errThree != nil {
			return errThree
		}

	}

	return nil
}
