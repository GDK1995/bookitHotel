package entities

import "time"

type Hotel struct {
	ID             int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Name           string    `json:"name" gorm:"not null"`
	Description    string    `json:"description" gorm:"null"`
	Address        string    `json:"address" gorm:"not null"`
	Phone          string    `json:"phone" gorm:"not null"`
	RoomCount      int       `json:"room_count" gorm:"not null;default:1"`
	AddedRoomCount int       `json:"added_room_count" gorm:"default:0"`
	Owner          int       `json:"owner" gorm:"not null;index"`
	Rate           float32   `json:"rate" gorm:"not null;default:0.0"`
	RateCount      int       `json:"rate_count" gorm:"not null;default:0"`
	CountryID      int       `json:"country" gorm:"not null;index"`
	Country        Country   `gorm:"foreignKey:CountryID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CityID         int       `json:"city" gorm:"not null;index"`
	City           City      `gorm:"foreignKey:CityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CheckInStart   time.Time `json:"check_in_start" gorm:"not null;type:time"`
	CheckInEnd     time.Time `json:"check_in_end" gorm:"not null;type:time"`
	CheckOutStart  time.Time `json:"check_out_start" gorm:"not null;type:time"`
	CheckOutEnd    time.Time `json:"check_out_end" gorm:"not null;type:time"`
	CreatedAt      time.Time
}

type HotelPhoto struct {
	ID      int    `json:"id" gorm:"primaryKey;autoIncrement"`
	HotelId int    `json:"hotel_id" gorm:"not null;index"`
	Url     string `json:"url" gorm:"not null"`
}

type City struct {
	ID        int     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string  `json:"name" gorm:"not null"`
	CountryID int     `json:"country" gorm:"not null;index"`
	Country   Country `gorm:"foreignKey:CountryID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

type Country struct {
	ID   int    `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"unique;not null" json:"name"`
}

type StaffRequest struct {
	ID            int    `json:"id" gorm:"primaryKey"`
	HotelID       int    `json:"hotel_id"`
	UserID        int    `json:"user_id"`
	Name          string `json:"name"`
	Surname       string `json:"surname"`
	JobPosition   string `json:"job_position"`
	RequestStatus string `json:"request_status" gorm:"not null;type:req_status;default:'pending'"`
}
