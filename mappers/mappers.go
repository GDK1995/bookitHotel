package mappers

import (
	"bookitHotel/entities"
	"bookitHotel/entitiesDTO"
)

func MapHotelToHotelSDTO(hotels []entities.Hotel) []entitiesDTO.HotelSDTO {
	var hotelSDTO []entitiesDTO.HotelSDTO
	for i := 0; i < len(hotels); i++ {
		var hotelDTO entitiesDTO.HotelSDTO
		hotelDTO.ID = hotels[i].ID
		hotelDTO.Name = hotels[i].Name
		hotelDTO.Description = hotels[i].Description
		hotelDTO.Address = hotels[i].Address
		hotelDTO.Phone = hotels[i].Phone
		hotelDTO.RoomCount = hotels[i].RoomCount
		hotelDTO.Owner = hotels[i].Owner
		hotelDTO.Rate = hotels[i].Rate
		hotelDTO.RateCount = hotels[i].RateCount
		hotelDTO.CountryID = hotels[i].CountryID
		hotelDTO.Country = hotels[i].Country
		hotelDTO.CityID = hotels[i].CityID
		hotelDTO.City = hotels[i].City
		hotelDTO.CheckInStart = hotels[i].CheckInStart
		hotelDTO.CheckInEnd = hotels[i].CheckInEnd
		hotelDTO.CheckOutStart = hotels[i].CheckOutStart
		hotelDTO.CheckOutEnd = hotels[i].CheckOutEnd
		hotelSDTO = append(hotelSDTO, hotelDTO)
	}

	return hotelSDTO
}

func MapHotelToHotelDTO(hotel entities.Hotel) entitiesDTO.HotelSDTO {
	var hotelDTO entitiesDTO.HotelSDTO
	hotelDTO.ID = hotel.ID
	hotelDTO.Name = hotel.Name
	hotelDTO.Description = hotel.Description
	hotelDTO.Address = hotel.Address
	hotelDTO.Phone = hotel.Phone
	hotelDTO.RoomCount = hotel.RoomCount
	hotelDTO.Owner = hotel.Owner
	hotelDTO.Rate = hotel.Rate
	hotelDTO.RateCount = hotel.RateCount
	hotelDTO.CountryID = hotel.CountryID
	hotelDTO.Country = hotel.Country
	hotelDTO.CityID = hotel.CityID
	hotelDTO.City = hotel.City
	hotelDTO.CheckInStart = hotel.CheckInStart
	hotelDTO.CheckInEnd = hotel.CheckInEnd
	hotelDTO.CheckOutStart = hotel.CheckOutStart
	hotelDTO.CheckOutEnd = hotel.CheckOutEnd
	return hotelDTO
}
