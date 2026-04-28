package main

import (
	"encoding/json"
	"bytes"
	"log"
	"net/http"
	"ride-sharing/shared/contracts"
	"ride-sharing/shared/util"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {
	//todo: handle trip service
	var reqBody contracts.PreviewTripRequest

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if reqBody.UserID == "" {
		http.Error(w, "user id is required", http.StatusBadRequest)
		return
	}

	jsonReqBody, err := json.Marshal(reqBody)
	if err != nil {
		log.Print(err)
		http.Error(w, "Internal Server err", http.StatusInternalServerError)
	}
	body := bytes.NewBuffer(jsonReqBody)



	//call to trip service
	ctx := r.Context()
	req, err := http.NewRequestWithContext(ctx,http.MethodPost,"http://trip-service:8083/preview",body)
	if err != nil{
		log.Print(err)
		http.Error(w, "Internal Server err", http.StatusInternalServerError)
	}
	req.Header.Set("Content-Type","application/json")
	client := &http.Client{}
	resp,err := client.Do(req)
	if err != nil{
		log.Print(err)
		http.Error(w, "Internal Server err", http.StatusInternalServerError)
	}
	defer resp.Body.Close()

	var respBody any
	log.Printf("Response status from trip service: %s", resp.Status)
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		http.Error(w, "failed to parse response body", http.StatusInternalServerError)
		return
	}


	response := contracts.APIResponse{
		Data: respBody,
	}

	util.WriteJson(w, http.StatusCreated, response)
	log.Println("Succcess")
}


