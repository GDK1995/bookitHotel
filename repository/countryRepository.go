package repository

import (
	"bookitHotel/entities"

	"gorm.io/gorm"
)

type CountryRepository interface {
	AddCountry(country entities.Country) error
	GetCountries() ([]entities.Country, error)
	DeleteCountry(countryId int) error
	UpdateCountry(updCountry entities.Country) error
	GetCountryById(countryId int) (entities.Country, error)
}

type countryRepository struct {
	gormDB *gorm.DB
}

func NewCountryRepository(gormDB *gorm.DB) CountryRepository {
	return &countryRepository{gormDB: gormDB}
}

func (countryRepository *countryRepository) AddCountry(country entities.Country) error {
	err := countryRepository.gormDB.Create(&country).Error
	if err != nil {
		return err
	}
	return nil
}

func (countryRepository *countryRepository) GetCountries() ([]entities.Country, error) {
	var countries []entities.Country
	err := countryRepository.gormDB.Find(&countries).Error
	if err != nil {
		return []entities.Country{}, err
	}

	return countries, nil
}

func (countryRepository *countryRepository) GetCountryById(countryId int) (entities.Country, error) {
	var country entities.Country
	err := countryRepository.gormDB.First(&country, countryId).Error
	if err != nil {
		return entities.Country{}, err
	}
	return country, nil
}

func (countryRepository *countryRepository) DeleteCountry(countryId int) error {
	err := countryRepository.gormDB.Delete(&entities.Country{}, countryId).Error
	if err != nil {
		return err
	}

	return nil
}

func (countryRepository *countryRepository) UpdateCountry(updCountry entities.Country) error {
	err := countryRepository.gormDB.Save(&updCountry).Error
	if err != nil {
		return err
	}

	return nil
}
