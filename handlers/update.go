package handlers

import (
	"ciputralife-api-hc/models"
	"ciputralife-api-hc/utils"
	"encoding/json"
	"net/http"
	"strings"
)

func UpdateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/update/")
	nik := strings.TrimSpace(path)

	people, err := utils.LoadData()
	if err != nil {
		http.Error(w, "Gagal Load Data", http.StatusInternalServerError)
		return
	}

	var input models.EmployeeUpdate
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON Body", http.StatusBadRequest)
		return
	}

	found := false

	for i, p := range people {
		w.Header().Set("Content-Type", "application/json")
		if p.Nik == nik {
			found = true
			// Menyimpan data lama
			oldNama := p.Nama
			oldTanggalLahir := p.Tanggal_Lahir
			oldJenisKelamin := p.Jenis_Kelamin
			oldDepartemen := p.Departemen

			if input.Nama != nil {
				people[i].Nama = *input.Nama
				if oldNama != *input.Nama {
					json.NewEncoder(w).Encode(models.Response{
						Message: "Perubahan Nama: " + oldNama + " menjadi " + *input.Nama + " Berhasil",
					})
				}
			}
			if input.Tanggal_Lahir != nil {
				people[i].Tanggal_Lahir = *input.Tanggal_Lahir
				if oldTanggalLahir != *input.Tanggal_Lahir {
					json.NewEncoder(w).Encode(models.Response{
						Message: "Perubahan Tanggal Lahir: " + oldTanggalLahir + " menjadi " + *input.Tanggal_Lahir + " Berhasil",
					})
				}
			}
			if input.Jenis_Kelamin != nil {
				people[i].Jenis_Kelamin = *input.Jenis_Kelamin
				if oldJenisKelamin != *input.Jenis_Kelamin {
					json.NewEncoder(w).Encode(models.Response{
						Message: "Perubahan Jenis Kelamin: " + oldJenisKelamin + " menjadi " + *input.Jenis_Kelamin + " Berhasil",
					})
				}
			}
			if input.Departemen != nil {
				people[i].Departemen = *input.Departemen
				if oldDepartemen != *input.Departemen {
					json.NewEncoder(w).Encode(models.Response{
						Message: "Perubahan Departemen: " + oldDepartemen + " menjadi " + *input.Departemen + " Berhasil",
					})
				}
			}
			break
		}
	}

	// Apabila nik tidak cocok / false
	if !found {
		resp := models.Response{
			Status:  false,
			Message: "NIK: " + nik + " Tidak ditemukan",
		}
		json.NewEncoder(w).Encode(resp)
		return
	}

	// Simpan ke file
	if err := utils.SaveData(people); err != nil {
		http.Error(w, "Gagal simpan data", http.StatusInternalServerError)
		return
	}
}
