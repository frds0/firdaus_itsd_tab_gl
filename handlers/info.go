package handlers

import (
	"ciputralife-api-hc/models"
	"ciputralife-api-hc/utils"
	"encoding/json"
	"net/http"
	"strings"
)

func InfoHandler(w http.ResponseWriter, r *http.Request) {

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/info/")
	nik := strings.TrimSpace(path)

	// Load Data
	people, err := utils.LoadData()
	if err != nil {
		http.Error(w, "Gagal membaca file JSON", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// Jika NIK kosong akan tampilkan semua
	if nik == "" {
		resp := models.Response{
			Status: true,
			Data:   people,
		}
		json.NewEncoder(w).Encode(resp)
		return
	}

	// Mencari jika nik ada
	for _, p := range people {
		if p.Nik == nik {
			resp := models.Response{
				Status: true,
				Data:   p,
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
	}

	// Jika nik tidak ditemukan
	resp := models.Response{
		Status:  false,
		Message: "NIK: " + nik + " Tidak ditemukan",
	}
	json.NewEncoder(w).Encode(resp)
}
