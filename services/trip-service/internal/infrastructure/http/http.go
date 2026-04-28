package http

import (
	"encoding/json"
	"log"
	// "fmt"
	"net/http"
	"ride-sharing/services/trip-service/internal/domain"
	"ride-sharing/shared/contracts"
	"ride-sharing/shared/util"
)

type TripHandler struct {
	Service domain.TripService
}

func (th *TripHandler) Preview(w http.ResponseWriter, r *http.Request) {
	var reqBody contracts.PreviewTripRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Failed to parse request body", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	trip, err := th.Service.GetRoute(ctx, &reqBody.Pickup, &reqBody.Destination)
	if err != nil {
		http.Error(w, "Internal Service Failure", http.StatusInternalServerError)
	}

	util.WriteJson(w, http.StatusCreated, trip)
}
