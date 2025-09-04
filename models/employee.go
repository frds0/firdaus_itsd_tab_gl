package models

type Employee struct {
	Nik           string `json:"nik"`
	Nama          string `json:"nama"`
	Tanggal_Lahir string `json:"tanggal_lahir"`
	Jenis_Kelamin string `json:"jenis_kelamin"`
	Departemen    string `json:"departemen"`
}

// Pointer untuk update Employee
type EmployeeUpdate struct {
	Nik           *string `json:"nik,omitempty"`
	Nama          *string `json:"nama,omitempty"`
	Tanggal_Lahir *string `json:"tanggal_lahir,omitempty"`
	Jenis_Kelamin *string `json:"jenis_kelamin,omitempty"`
	Departemen    *string `json:"departemen,omitempty"`
}

type Response struct {
	Status  bool        `json:"status,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}
