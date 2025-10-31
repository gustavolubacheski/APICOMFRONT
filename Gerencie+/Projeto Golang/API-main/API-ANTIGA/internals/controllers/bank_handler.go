package controllers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/services"
)

type BankHandler struct {
	service *services.BankService
}

func NewBankHandler(service *services.BankService) *BankHandler {
	return &BankHandler{service: service}
}

func (h *BankHandler) GetBanks(w http.ResponseWriter, r *http.Request) {
	banks, err := h.service.GetAllBanks()
	if err != nil {
		log.Printf("Error retrieving banks: %v", err)
		http.Error(w, "Failed to retrieve banks: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(banks)
}
