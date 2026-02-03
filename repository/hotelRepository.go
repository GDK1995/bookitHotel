package repository

import (
	"bookitHotel/entities"

	"gorm.io/gorm"
)

type HotelRepository interface {
	AddHotel(hotel entities.Hotel) (int, error)
	GetAllHotels() ([]entities.Hotel, error)
	GetHotelById(hotelId int) (entities.Hotel, error)
	DeleteHotel(hotelId int) error
	UpdateHotel(updHotel entities.Hotel) error
	AddHotelPhoto(photo entities.HotelPhoto) error
	GetPhotoByHotelId(hotelId int) ([]entities.HotelPhoto, error)
	DeleteHotelPhoto(photoId int) error
	DeleteHotelPhotoByHotelID(hotelID int) error
}

type hotelRepository struct {
	gormDB *gorm.DB
}

func NewHotelRepository(gormDB *gorm.DB) HotelRepository {
	return &hotelRepository{gormDB: gormDB}
}

func (hotelRepository *hotelRepository) AddHotel(hotel entities.Hotel) (int, error) {
	err := hotelRepository.gormDB.Create(&hotel).Error
	if err != nil {
		return 0, err
	}

	return hotel.ID, nil
}

func (hotelRepository *hotelRepository) GetAllHotels() ([]entities.Hotel, error) {
	var hotels []entities.Hotel
	err := hotelRepository.gormDB.Preload("Country").Preload("City").Preload("City.Country").Find(&hotels).Error
	if err != nil {
		return []entities.Hotel{}, err
	}

	return hotels, nil
}

func (hotelRepository *hotelRepository) GetHotelById(hotelId int) (entities.Hotel, error) {
	var hotel entities.Hotel
	err := hotelRepository.gormDB.Preload("Country").Preload("City").Preload("City.Country").First(&hotel, hotelId).Error
	if err != nil {
		return entities.Hotel{}, err
	}

	return hotel, nil
}

func (hotelRepository *hotelRepository) DeleteHotel(hotelId int) error {
	err := hotelRepository.gormDB.Delete(&entities.Hotel{}, hotelId).Error
	if err != nil {
		return err
	}
	return nil
}

func (hotelRepository *hotelRepository) UpdateHotel(updHotel entities.Hotel) error {
	err := hotelRepository.gormDB.Save(&updHotel).Error
	if err != nil {
		return err
	}

	return nil
}

func (hotelRepository *hotelRepository) AddHotelPhoto(photo entities.HotelPhoto) error {
	err := hotelRepository.gormDB.Create(&photo).Error
	if err != nil {
		return err
	}

	return nil
}

func (hotelRepository *hotelRepository) GetPhotoByHotelId(hotelId int) ([]entities.HotelPhoto, error) {
	var hotelPhotos []entities.HotelPhoto
	err := hotelRepository.gormDB.Where("hotel_id = ?", hotelId).Find(&hotelPhotos).Error
	if err != nil {
		return []entities.HotelPhoto{}, err
	}

	return hotelPhotos, nil
}

func (hotelRepository *hotelRepository) DeleteHotelPhoto(photoId int) error {
	err := hotelRepository.gormDB.Delete(&entities.HotelPhoto{}, photoId).Error
	if err != nil {
		return err
	}

	return nil
}

func (hotelRepository *hotelRepository) DeleteHotelPhotoByHotelID(hotelID int) error {
	err := hotelRepository.gormDB.Where("hotel_id = ?", hotelID).Delete(&entities.HotelPhoto{}).Error
	if err != nil {
		return err
	}

	return nil
}
