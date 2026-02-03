package handlers

import (
	"bookitHotel/entities"
	"bookitHotel/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type CountryHandler interface {
	AddCountryPost(w http.ResponseWriter, r *http.Request)
	GetCountriesGet(w http.ResponseWriter, r *http.Request)
	DeleteCountryDelete(w http.ResponseWriter, r *http.Request)
	UpdateCountryPatch(w http.ResponseWriter, r *http.Request)
}

type countryHandler struct {
	countryService services.CountryService
}

func NewCountryHandler(countryService services.CountryService) CountryHandler {
	return &countryHandler{countryService: countryService}
}

func (countryHandler *countryHandler) AddCountryPost(w http.ResponseWriter, r *http.Request) {
	var country entities.Country
	err := json.NewDecoder(r.Body).Decode(&country)
	if err != nil {
		return
	}

	errTwo := countryHandler.countryService.AddCountryS(country)
	if errTwo != nil {
		return
	}
}

func (countryHandler *countryHandler) GetCountriesGet(w http.ResponseWriter, r *http.Request) {
	countries, err := countryHandler.countryService.GetCountriesS()
	if err != nil {
		return
	}
	errTwo := json.NewEncoder(w).Encode(countries)
	if errTwo != nil {
		return
	}
}

func (countryHandler *countryHandler) DeleteCountryDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["country_id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return
	}

	errTwo := countryHandler.countryService.DeleteCountryS(id)
	if errTwo != nil {
		return
	}
}

func (countryHandler *countryHandler) UpdateCountryPatch(w http.ResponseWriter, r *http.Request) {
	var updCountry entities.Country
	err := json.NewDecoder(r.Body).Decode(&updCountry)
	if err != nil {
		return
	}

	errTwo := countryHandler.countryService.UpdateCountryS(updCountry)
	if errTwo != nil {
		return
	}
}
