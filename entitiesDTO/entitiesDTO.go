package entitiesDTO

import (
	"bookitHotel/entities"
	"mime/multipart"
	"time"
)

type HotelDTO struct {
	Name          string                  `json:"name"`
	Description   string                  `json:"description"`
	Address       string                  `json:"address"`
	Phone         string                  `json:"phone"`
	RoomCount     int                     `json:"room_count"`
	Owner         int                     `json:"owner"`
	Rate          float32                 `json:"rate"`
	RateCount     int                     `json:"rate_count"`
	CountryID     int                     `json:"country"`
	CityID        int                     `json:"city"`
	CheckInStart  time.Time               `json:"check_in_start"`
	CheckInEnd    time.Time               `json:"check_in_end"`
	CheckOutStart time.Time               `json:"check_out_start"`
	CheckOutEnd   time.Time               `json:"check_out_end"`
	Url           []*multipart.FileHeader `json:"url"`
}

type HotelSDTO struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Address       string  `json:"address"`
	Phone         string  `json:"phone"`
	RoomCount     int     `json:"room_count"`
	Owner         int     `json:"owner"`
	Rate          float32 `json:"rate"`
	RateCount     int     `json:"rate_count"`
	CountryID     int     `json:"country"`
	Country       entities.Country
	CityID        int `json:"city"`
	City          entities.City
	CheckInStart  time.Time `json:"check_in_start"`
	CheckInEnd    time.Time `json:"check_in_end"`
	CheckOutStart time.Time `json:"check_out_start"`
	CheckOutEnd   time.Time `json:"check_out_end"`
	CreatedAt     time.Time
}

type HotelPhotoDTO struct {
	ID  int                     `json:"id"`
	Url []*multipart.FileHeader `json:"url"`
}

type HotelPhotosDeleteDTO struct {
	PhotoId []int `json:"photo_id"`
}

type RequestDTO struct {
	ID            int    `json:"id"`
	RequestStatus string `json:"request_status"`
}

type RequestResDTO struct {
	HotelID       int    `json:"hotel_id"`
	UserID        int    `json:"user_id"`
	JobPosition   string `json:"job_position"`
	RequestStatus string `json:"request_status"`
}

type HotelIDs struct {
	ID int `json:"hotel_id"`
}

type RoomCountDTO struct {
	HotelID   int `json:"hotel_id"`
	RoomCount int `json:"room_count"`
}
