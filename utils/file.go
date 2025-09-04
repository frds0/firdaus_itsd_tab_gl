package utils

import (
	"ciputralife-api-hc/models"
	"encoding/json"
	"io"
	"os"
)

func LoadData() ([]models.Employee, error) {
	// Read JSON
	data, err := os.Open("dataset.json")
	if err != nil {
		return nil, err
	}

	defer data.Close()

	val, err := io.ReadAll(data)
	if err != nil {
		return nil, err
	}

	var people []models.Employee
	if err := json.Unmarshal(val, &people); err != nil {
		return nil, err
	}

	return people, nil
}

// Simpan data ke JSON
func SaveData(people []models.Employee) error {
	data, err := os.Create("dataset.json")
	if err != nil {
		return err
	}

	defer data.Close()

	encoder := json.NewEncoder(data)
	return encoder.Encode(people)
}
