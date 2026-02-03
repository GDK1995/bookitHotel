package repository

import (
	"bookitHotel/entities"

	"gorm.io/gorm"
)

type CityRepository interface {
	AddCity(city entities.City) error
	GetCityById(cityId int) (entities.City, error)
	GetAllCity() ([]entities.City, error)
	DeleteCity(cityId int) error
	UpdateCity(updCity entities.City) error
}

type cityRepository struct {
	gormDB *gorm.DB
}

func NewCityRepository(gormDB *gorm.DB) CityRepository {
	return &cityRepository{gormDB: gormDB}
}

func (cityRepository *cityRepository) AddCity(city entities.City) error {
	err := cityRepository.gormDB.Create(&city).Error
	if err != nil {
		return err
	}

	return nil
}

func (cityRepository *cityRepository) GetCityById(cityId int) (entities.City, error) {
	var city entities.City
	err := cityRepository.gormDB.Preload("Country").First(&city, cityId).Error
	if err != nil {
		return entities.City{}, err
	}

	return city, nil
}

func (cityRepository *cityRepository) GetAllCity() ([]entities.City, error) {
	var cityList []entities.City
	err := cityRepository.gormDB.Preload("Country").Find(&cityList).Error
	if err != nil {
		return []entities.City{}, err
	}

	return cityList, nil
}

func (cityRepository *cityRepository) DeleteCity(cityId int) error {
	err := cityRepository.gormDB.Delete(&entities.City{}, cityId).Error
	if err != nil {
		return err
	}

	return nil
}

func (cityRepository *cityRepository) UpdateCity(updCity entities.City) error {
	err := cityRepository.gormDB.Save(&updCity).Error
	if err != nil {
		return err
	}

	return nil
}
