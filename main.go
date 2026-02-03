package main

import (
	"bookitHotel/entities"
	"bookitHotel/handlers"
	"bookitHotel/rabbit"
	"bookitHotel/repository"
	"bookitHotel/services"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"net/http"

	_ "github.com/lib/pq"

	"github.com/streadway/amqp"
)

var gormDB *gorm.DB

func InitDB() {
	connection := "user=postgres password=Postgresql1995! dbname=bookitHotel host=hotel-db port=5432 sslmode=disable"
	var err error

	for i := 1; i <= 15; i++ {
		gormDB, err = gorm.Open(postgres.Open(connection), &gorm.Config{})
		if err == nil {
			fmt.Println("✅ Connected to DB")
			break
		}
		fmt.Printf("⏳ DB not ready, retry %d/15: %v\n", i, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	gormDB.Exec(`
            DO $$
            BEGIN
                IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'req_status') THEN
                    CREATE TYPE req_status AS ENUM ('pending', 'approved', 'rejected');
                END IF;
            END$$;
        `)

	errTwo := gormDB.AutoMigrate(&entities.Hotel{}, &entities.HotelPhoto{}, &entities.City{}, &entities.Country{}, &entities.StaffRequest{})
	if errTwo != nil {
		fmt.Println("Failed to auto-migrate: %v", errTwo)
	}
}
func CloseDB() {
	db, err := gormDB.DB()
	if err != nil {
		return
	}

	errTwo := db.Close()
	if errTwo != nil {
		return
	}
}

func main() {
	InitDB()
	defer CloseDB()

	rabbitURL := "amqp://guest:guest@rabbitmq:5672/"
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		fmt.Println(err, "Failed to connect to RabbitMQ")
	}
	defer conn.Close()

	//staff request consume
	ch, errTwo := conn.Channel()
	if errTwo != nil {
		log.Fatal("Channel error ", errTwo)
	}
	defer ch.Close()

	msgs, err := rabbit.DeclareStaffReqQueue(ch)
	if err != nil {
		fmt.Println("Failed")
	}

	//staff status change publish
	staffPubCh, errThree := conn.Channel()
	if errThree != nil {
		fmt.Println("Failed to connect staffPubCh")
	}

	errFour := rabbit.DeclareStaffReqPublish(staffPubCh)
	if errFour != nil {
		return
	}

	var eventService services.EventStaffRService
	eventServ := services.NewEventStaffRService(staffPubCh, "staff_exchange", "staff.join")
	eventService = eventServ

	//delete room when delete hotel
	roomPubCh, errFourteen := conn.Channel()
	if errFourteen != nil {
		fmt.Println("Failed to connect roomPubCh")
	}

	errFifteen := rabbit.DeclareRoomDeletePub(roomPubCh)
	if errFifteen != nil {
		return
	}

	var eventRoomService services.RoomDService
	eventRoomServ := services.NewRoomDService(roomPubCh, "hotel.event", "hotel.deleted")
	eventRoomService = eventRoomServ

	//set room count when add hotel
	roomCountCh, errThirty := conn.Channel()
	if errThirty != nil {
		return
	}

	errFourty := rabbit.DeclareRoomCountPub(roomCountCh)
	if errFourty != nil {
		return
	}

	var eventRoomCountService services.RoomCountService
	eventRoomCountServ := services.NewRoomCountService(roomCountCh, "room_exchange", "room.count")
	eventRoomCountService = eventRoomCountServ

	var countryRepository repository.CountryRepository
	countryRepo := repository.NewCountryRepository(gormDB)
	countryRepository = countryRepo

	var cityRepository repository.CityRepository
	cityRepo := repository.NewCityRepository(gormDB)
	cityRepository = cityRepo

	var hotelRepository repository.HotelRepository
	hotelRepo := repository.NewHotelRepository(gormDB)
	hotelRepository = hotelRepo

	var requestRepository repository.RequestRepository
	requestRepo := repository.NewRequestRepository(gormDB)
	requestRepository = requestRepo

	var countryService services.CountryService
	countryServ := services.NewCountryService(countryRepository)
	countryService = countryServ

	var cityService services.CityService
	cityServ := services.NewCityService(cityRepository)
	cityService = cityServ

	var hotelService services.HotelService
	hotelServ := services.NewHotelService(hotelRepository, eventRoomService, eventRoomCountService)
	hotelService = hotelServ

	var requestService services.RequestService
	requestServ := services.NewRequestService(requestRepository, eventService)
	requestService = requestServ

	var countryHandler handlers.CountryHandler
	countryHandl := handlers.NewCountryHandler(countryService)
	countryHandler = countryHandl

	var cityHandler handlers.CityHandler
	cityHandl := handlers.NewCityHandler(cityService)
	cityHandler = cityHandl

	var hotelHandler handlers.HotelHandler
	hotelHandl := handlers.NewHotelHandler(hotelService)
	hotelHandler = hotelHandl

	var requestHandler handlers.RequestHandler
	requestHand := handlers.NewReqHandler(requestService)
	requestHandler = requestHand

	go func() {
		for msg := range msgs {
			var request entities.StaffRequest
			errNine := json.Unmarshal(msg.Body, &request)
			if errNine != nil {
				log.Println("JSON error:", errNine)
				continue
			}
			errTen := requestService.AddStaffRequestS(request)
			if errTen != nil {
				msg.Nack(false, true)
				continue
			}
			msg.Ack(false)
		}
	}()

	router := mux.NewRouter()
	router.HandleFunc("/country", countryHandler.AddCountryPost).Methods("POST")
	router.HandleFunc("/country", countryHandler.GetCountriesGet).Methods("GET")
	router.HandleFunc("/country/{country_id}", countryHandler.DeleteCountryDelete).Methods("DELETE")
	router.HandleFunc("/country", countryHandler.UpdateCountryPatch).Methods("PATCH")

	router.HandleFunc("/city", cityHandler.AddCityPost).Methods("POST")
	router.HandleFunc("/city", cityHandler.GetAllCityGet).Methods("GET")
	router.HandleFunc("/city/{city_id}", cityHandler.DeleteCityDelete).Methods("DELETE")
	router.HandleFunc("/city", cityHandler.UpdateCityPatch).Methods("PATCH")

	router.HandleFunc("/hotel", hotelHandler.AddHotelPost).Methods("POST")
	router.HandleFunc("/hotel", hotelHandler.GetAllHotelsGet).Methods("GET")
	router.HandleFunc("/hotel/{hotel_id}", hotelHandler.GetHotelByIdGet).Methods("GET")
	router.HandleFunc("/hotel/{id}", hotelHandler.DeleteHotelDelete).Methods("DELETE")
	router.HandleFunc("/hotel", hotelHandler.UpdateHotelPatch).Methods("PATCH")

	router.HandleFunc("/hotel/photo", hotelHandler.AddHotelPhotoPost).Methods("POST")
	router.HandleFunc("/hotel/photo", hotelHandler.DeleteHotelPhotoDelete).Methods("DELETE")
	router.HandleFunc("/hotel/photo/{hotel_id}", hotelHandler.DeleteHotelPhotoByHotelIDDelete).Methods("DELETE")
	router.HandleFunc("/hotel/photo/{id}", hotelHandler.GetPhotoOfHotelGet).Methods("GET")

	router.HandleFunc("/join-request", requestHandler.GetAllReq).Methods("GET")
	router.HandleFunc("/join-request/{hotel_id}", requestHandler.GetPendingReqByHotelIDGet).Methods("GET")
	router.HandleFunc("/join-request", requestHandler.UpdateReqPatch).Methods("PATCH")

	fs := http.FileServer(http.Dir("/app/uploads"))
	router.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", fs))

	server := http.Server{
		Addr:    ":5052",
		Handler: router,
	}
	errFive := server.ListenAndServe()
	if errFive != nil {
		log.Fatal("Server can not start : ", errFive)
	}
}
