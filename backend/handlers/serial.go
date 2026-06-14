package handlers

import (
	"encoding/json"
	"greenapple-backend/db"
	"log"
	"net/http"
	"os"
)

type serialRequest struct {
	MaterialCode string `json:"materialCode"`
	SerialNumber string `json:"serialNumber"`
	DealerCode   string `json:"dealerCode"`
	AccessKey    string `json:"accessKey"`
}

type serialResponse struct {
	ResponseStatus  string `json:"responseStatus"`
	ResponseMessage string `json:"responseMessage"`
}

// ValidateSerial is the BFL-facing endpoint.
// BFL calls: POST /api/serial/validate
// with JSON body: {"materialCode","serialNumber","dealerCode","accessKey"}
func ValidateSerial(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req serialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(serialResponse{ResponseStatus: "2", ResponseMessage: "Invalid request format"})
		return
	}

	// Validate access key
	expectedKey := os.Getenv("BFL_ACCESS_KEY")
	if expectedKey == "" || req.AccessKey != expectedKey {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(serialResponse{ResponseStatus: "3", ResponseMessage: "Unauthorized"})
		logValidation(req, "3", "Unauthorized")
		return
	}

	if req.SerialNumber == "" || req.MaterialCode == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(serialResponse{ResponseStatus: "2", ResponseMessage: "Missing required fields"})
		return
	}

	var isValid int
	err := db.DB.QueryRow(
		`SELECT is_valid FROM serial_numbers WHERE serial_number = ? AND material_code = ?`,
		req.SerialNumber, req.MaterialCode,
	).Scan(&isValid)

	var resp serialResponse
	if err != nil {
		// Serial number not found
		resp = serialResponse{ResponseStatus: "1", ResponseMessage: "Invalid Serial Number"}
	} else if isValid == 0 {
		resp = serialResponse{ResponseStatus: "1", ResponseMessage: "Serial Number Deactivated"}
	} else {
		resp = serialResponse{ResponseStatus: "0", ResponseMessage: "Valid Serial Number"}
	}

	logValidation(req, resp.ResponseStatus, resp.ResponseMessage)
	json.NewEncoder(w).Encode(resp)
}

func logValidation(req serialRequest, status, msg string) {
	_, err := db.DB.Exec(
		`INSERT INTO bfl_validation_log (material_code, serial_number, dealer_code, response_status, response_msg) VALUES (?,?,?,?,?)`,
		req.MaterialCode, req.SerialNumber, req.DealerCode, status, msg,
	)
	if err != nil {
		log.Printf("failed to log validation: %v", err)
	}
}
