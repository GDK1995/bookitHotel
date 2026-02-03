package handlers

import (
	"bookitHotel/entitiesDTO"
	"bookitHotel/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type RequestHandler interface {
	GetAllReq(w http.ResponseWriter, r *http.Request)
	GetPendingReqByHotelIDGet(w http.ResponseWriter, r *http.Request)
	UpdateReqPatch(w http.ResponseWriter, r *http.Request)
}

type requestHandler struct {
	requestService services.RequestService
}

func NewReqHandler(requestService services.RequestService) RequestHandler {
	return &requestHandler{requestService: requestService}
}

func (requestHandler *requestHandler) GetAllReq(w http.ResponseWriter, r *http.Request) {
	reqs, err := requestHandler.requestService.GetAllReq()
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&reqs)
	if errTwo != nil {
		return
	}
}

func (requestHandler *requestHandler) GetPendingReqByHotelIDGet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strID := vars["hotel_id"]

	id, err := strconv.Atoi(strID)
	if err != nil {
		return
	}

	reqs, errTwo := requestHandler.requestService.GetPendingReqByHotelIdS(id)
	if errTwo != nil {
		return
	}

	errThree := json.NewEncoder(w).Encode(&reqs)
	if errThree != nil {
		return
	}
}

func (requestHandler *requestHandler) UpdateReqPatch(w http.ResponseWriter, r *http.Request) {
	var reqDTO entitiesDTO.RequestDTO
	err := json.NewDecoder(r.Body).Decode(&reqDTO)
	if err != nil {
		return
	}

	errTwo := requestHandler.requestService.UpdateRequestS(reqDTO)
	if errTwo != nil {
		return
	}
}
