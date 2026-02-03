package handlers

import (
	"bookitHotel/entities"
	"bookitHotel/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type CityHandler interface {
	AddCityPost(w http.ResponseWriter, r *http.Request)
	GetAllCityGet(w http.ResponseWriter, r *http.Request)
	DeleteCityDelete(w http.ResponseWriter, r *http.Request)
	UpdateCityPatch(w http.ResponseWriter, r *http.Request)
}

type cityHandler struct {
	cityService services.CityService
}

func NewCityHandler(cityService services.CityService) CityHandler {
	return &cityHandler{cityService: cityService}
}

func (cityHandler *cityHandler) AddCityPost(w http.ResponseWriter, r *http.Request) {
	var city entities.City
	err := json.NewDecoder(r.Body).Decode(&city)
	if err != nil {
		return
	}

	errTwo := cityHandler.cityService.AddCityS(city)
	if errTwo != nil {
		return
	}
}

func (cityHandler *cityHandler) GetAllCityGet(w http.ResponseWriter, r *http.Request) {
	cityList, err := cityHandler.cityService.GetAllCityS()
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&cityList)
	if errTwo != nil {
		return
	}
}

func (cityHandler *cityHandler) DeleteCityDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strId := vars["city_id"]

	id, err := strconv.Atoi(strId)
	if err != nil {
		return
	}

	errTwo := cityHandler.cityService.DeleteCityS(id)
	if errTwo != nil {
		return
	}
}

func (cityHandler *cityHandler) UpdateCityPatch(w http.ResponseWriter, r *http.Request) {
	var updCity entities.City

	err := json.NewDecoder(r.Body).Decode(&updCity)
	if err != nil {
		return
	}

	errTwo := cityHandler.cityService.UpdateCityS(updCity)
	if errTwo != nil {
		return
	}
}
