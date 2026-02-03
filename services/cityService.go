package services

import (
	"bookitHotel/entities"
	"bookitHotel/repository"
)

type CityService interface {
	AddCityS(city entities.City) error
	GetAllCityS() ([]entities.City, error)
	DeleteCityS(cityId int) error
	UpdateCityS(updCity entities.City) error
}

type cityService struct {
	cityRepository repository.CityRepository
}

func NewCityService(cityRepository repository.CityRepository) CityService {
	return &cityService{cityRepository: cityRepository}
}

func (cityService *cityService) AddCityS(city entities.City) error {
	err := cityService.cityRepository.AddCity(city)
	if err != nil {
		return err
	}

	return nil
}

func (cityService *cityService) GetAllCityS() ([]entities.City, error) {
	cityList, err := cityService.cityRepository.GetAllCity()
	if err != nil {
		return nil, err
	}

	return cityList, nil
}

func (cityService *cityService) DeleteCityS(cityId int) error {
	err := cityService.cityRepository.DeleteCity(cityId)
	if err != nil {
		return err
	}

	return nil
}

func (cityService *cityService) UpdateCityS(updCity entities.City) error {
	city, err := cityService.cityRepository.GetCityById(updCity.ID)
	if err != nil {
		return err
	}

	if updCity.Name != "" && city.Name != updCity.Name {
		city.Name = updCity.Name
	}
	if updCity.CountryID != 0 && city.CountryID != updCity.CountryID {
		city.CountryID = updCity.CountryID
	}

	errTwo := cityService.cityRepository.UpdateCity(city)
	if errTwo != nil {
		return errTwo
	}

	return nil
}
