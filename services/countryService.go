package services

import (
	"bookitHotel/entities"
	"bookitHotel/repository"
	"fmt"
)

type CountryService interface {
	AddCountryS(country entities.Country) error
	GetCountriesS() ([]entities.Country, error)
	DeleteCountryS(countryId int) error
	UpdateCountryS(updCountry entities.Country) error
}

type countryService struct {
	countryRepository repository.CountryRepository
}

func NewCountryService(countryRepository repository.CountryRepository) CountryService {
	return &countryService{countryRepository: countryRepository}
}

func (countryService *countryService) AddCountryS(country entities.Country) error {
	fmt.Println("country", country)
	err := countryService.countryRepository.AddCountry(country)
	if err != nil {
		return err
	}

	return nil
}

func (countryService *countryService) GetCountriesS() ([]entities.Country, error) {
	countries, err := countryService.countryRepository.GetCountries()
	if err != nil {
		return []entities.Country{}, err
	}

	return countries, nil
}

func (countryService *countryService) DeleteCountryS(countryId int) error {
	err := countryService.countryRepository.DeleteCountry(countryId)
	if err != nil {
		return err
	}

	return nil
}

func (countryService *countryService) UpdateCountryS(updCountry entities.Country) error {
	country, err := countryService.countryRepository.GetCountryById(updCountry.ID)
	if err != nil {
		return err
	}

	if updCountry.Name != country.Name {
		country.Name = updCountry.Name
	}

	errTwo := countryService.countryRepository.UpdateCountry(country)
	if errTwo != nil {
		return errTwo
	}

	return nil
}
