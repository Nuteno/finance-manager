package storage

import (
	"encoding/json"
	"finance-manager/models"
	"os"
)

func SaveOperationsToFile(operations []models.Operation, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	err = encoder.Encode(operations)
	return err
}

func LoadOperationsFromFile(filename string) ([]models.Operation, error) {
	var operations []models.Operation
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&operations)
	return operations, err
}
