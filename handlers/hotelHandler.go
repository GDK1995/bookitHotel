package handlers

import (
	"bookitHotel/entities"
	"bookitHotel/entitiesDTO"
	"bookitHotel/services"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type HotelHandler interface {
	AddHotelPost(w http.ResponseWriter, r *http.Request)
	AddHotelPhotoPost(w http.ResponseWriter, r *http.Request)
	GetAllHotelsGet(w http.ResponseWriter, r *http.Request)
	GetHotelByIdGet(w http.ResponseWriter, r *http.Request)
	DeleteHotelDelete(w http.ResponseWriter, r *http.Request)
	UpdateHotelPatch(w http.ResponseWriter, r *http.Request)
	DeleteHotelPhotoDelete(w http.ResponseWriter, r *http.Request)
	GetPhotoOfHotelGet(w http.ResponseWriter, r *http.Request)
	DeleteHotelPhotoByHotelIDDelete(w http.ResponseWriter, r *http.Request)
}

type hotelHandler struct {
	hotelService services.HotelService
}

func NewHotelHandler(hotelService services.HotelService) HotelHandler {
	return &hotelHandler{hotelService: hotelService}
}

func (hotelHandler *hotelHandler) AddHotelPost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		fmt.Println(err)
		return
	}

	roomCount, errTen := strconv.Atoi(r.FormValue("room_count"))
	if errTen != nil {
		fmt.Println(errTen)
		return
	}
	ownerId, errTwo := strconv.Atoi(r.FormValue("owner"))
	if errTwo != nil {
		fmt.Println(errTwo)
		return
	}
	rate, errThree := strconv.ParseFloat(r.FormValue("rate"), 32)
	if errThree != nil {
		fmt.Println(errThree)
		return
	}

	rateCount, errFour := strconv.Atoi(r.FormValue("rate_count"))
	if errFour != nil {
		fmt.Println(errFour)
		return
	}

	country, errFive := strconv.Atoi(r.FormValue("country"))
	if errFive != nil {
		fmt.Println(errFive)
		return
	}

	city, errSix := strconv.Atoi(r.FormValue("city"))
	if errSix != nil {
		fmt.Println(errSix)
		return
	}

	layout := "15:04"
	checkInStart, errSeven := time.Parse(layout, r.FormValue("check_in_start"))
	if errSeven != nil {
		fmt.Println(errSeven)
		return
	}

	checkInEnd, errFourty := time.Parse(layout, r.FormValue("check_in_start"))
	if errFourty != nil {
		fmt.Println(errFourty)
		return
	}

	checkOutStart, errEight := time.Parse(layout, r.FormValue("check_out_start"))
	if errEight != nil {
		fmt.Println(errEight)
		return
	}

	checkOutEnd, errSixty := time.Parse(layout, r.FormValue("check_out_start"))
	if errSixty != nil {
		fmt.Println(errSixty)
		return
	}

	hotelDTO := entitiesDTO.HotelDTO{
		Name:          r.FormValue("name"),
		Description:   r.FormValue("description"),
		Address:       r.FormValue("address"),
		Phone:         r.FormValue("phone"),
		RoomCount:     roomCount,
		Owner:         ownerId,
		Rate:          float32(rate),
		RateCount:     rateCount,
		CountryID:     country,
		CityID:        city,
		CheckOutStart: checkOutStart,
		CheckInEnd:    checkInEnd,
		CheckInStart:  checkInStart,
		CheckOutEnd:   checkOutEnd,
		Url:           r.MultipartForm.File["url"],
	}

	fmt.Println("hoye", hotelDTO)

	errNine := hotelHandler.hotelService.AddHotelS(hotelDTO)
	if errNine != nil {
		return
	}
}

func (hotelHandler *hotelHandler) GetAllHotelsGet(w http.ResponseWriter, r *http.Request) {
	hotels, err := hotelHandler.hotelService.GetHotelS()
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&hotels)
	if errTwo != nil {
		return
	}
}

func (hotelHandler *hotelHandler) GetHotelByIdGet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["hotel_id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return
	}

	hotel, errThree := hotelHandler.hotelService.GetHotelByIdS(id)
	if errThree != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(hotel)
	if errTwo != nil {
		return
	}
}

func (hotelHandler *hotelHandler) DeleteHotelDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return
	}

	errTwo := hotelHandler.hotelService.DeleteHotelS(id)
	if errTwo != nil {
		return
	}
}

func (hotelHandler *hotelHandler) UpdateHotelPatch(w http.ResponseWriter, r *http.Request) {
	var updHotel entities.Hotel
	err := json.NewDecoder(r.Body).Decode(&updHotel)
	if err != nil {
		return
	}

	errTwo := hotelHandler.hotelService.UpdateHotelS(updHotel)
	if errTwo != nil {
		return
	}
}

func (hotelHandler *hotelHandler) AddHotelPhotoPost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		return
	}

	strId := r.FormValue("id")
	hotelId, errThree := strconv.Atoi(strId)
	if errThree != nil {
		return
	}

	errTwo := hotelHandler.hotelService.AddHotelPhoto(hotelId, r.MultipartForm.File["url"])
	if errTwo != nil {
		return
	}
}

func (hotelHandler *hotelHandler) DeleteHotelPhotoDelete(w http.ResponseWriter, r *http.Request) {
	var photoIds entitiesDTO.HotelPhotosDeleteDTO
	err := json.NewDecoder(r.Body).Decode(&photoIds)
	if err != nil {
		fmt.Println("err", err)
		return
	}

	errTwo := hotelHandler.hotelService.DeleteHotelPhotoS(photoIds)
	if errTwo != nil {
		return
	}
}

func (hotelHandler *hotelHandler) DeleteHotelPhotoByHotelIDDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strId := vars["hotel_id"]

	hotelId, errThree := strconv.Atoi(strId)
	if errThree != nil {
		return
	}

	err := hotelHandler.hotelService.DeleteHotelPhotoByHotelIDS(hotelId)
	if err != nil {
		return
	}
}

func (hotelHandler *hotelHandler) GetPhotoOfHotelGet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strId := vars["id"]

	id, errThree := strconv.Atoi(strId)
	if errThree != nil {
		return
	}

	photos, err := hotelHandler.hotelService.GetPhotoOfHotel(id)
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(photos)
	if errTwo != nil {
		return
	}
}
