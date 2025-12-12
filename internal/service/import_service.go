package service

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/models"
	"github.com/SurovIvan/drustore_project/internal/repository"
)

type ImportService struct {
	productRepo *repository.ProductRepository
}

func NewImportService(productRepo *repository.ProductRepository) *ImportService {
	return &ImportService{productRepo: productRepo}
}

func (s *ImportService) ImportProductsFromCSV(file multipart.File) (*dto.ImportResponse, error) {
	startTime := time.Now()
	log.Println("[IMPORT] Started processing CSV file...")

	reader := csv.NewReader(file)
	reader.Comma = ';'

	_, err := reader.Read()
	if err != nil {
		log.Printf("[IMPORT] Error reading header: %v", err)
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	catMap, err := s.productRepo.GetCategoryMapHelper()
	if err != nil {
		log.Printf("[IMPORT] Error loading categories: %v", err)
		return nil, fmt.Errorf("failed to load categories: %w", err)
	}

	var productsToInsert []models.Product
	response := &dto.ImportResponse{}
	lineNum := 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		lineNum++
		if err != nil {
			msg := fmt.Sprintf("Line %d: parse error", lineNum)
			response.Errors = append(response.Errors, msg)
			log.Printf("[IMPORT] %s: %v", msg, err)
			response.FailedCount++
			continue
		}

		if len(record) < 7 {
			msg := fmt.Sprintf("Line %d: not enough fields (got %d, want 7)", lineNum, len(record))
			response.Errors = append(response.Errors, msg)
			log.Printf("[IMPORT] %s", msg)
			response.FailedCount++
			continue
		}

		catName := strings.TrimSpace(record[3])
		catID, ok := catMap[catName]
		if !ok {
			msg := fmt.Sprintf("Line %d: category '%s' not found", lineNum, catName)
			response.Errors = append(response.Errors, msg)
			response.FailedCount++
			continue
		}

		prescReq, _ := strconv.ParseBool(record[6])

		product := models.Product{
			Name:                 strings.TrimSpace(record[0]),
			Inn:                  strings.TrimSpace(record[1]),
			Manufacturer:         strings.TrimSpace(record[2]),
			CategoryID:           catID,
			Form:                 strings.TrimSpace(record[4]),
			Dosage:               strings.TrimSpace(record[5]),
			PrescriptionRequired: prescReq,
		}

		productsToInsert = append(productsToInsert, product)
		response.SuccessCount++
	}

	if len(productsToInsert) > 0 {
		log.Printf("[IMPORT] Inserting %d products to DB...", len(productsToInsert)) // ЛОГ: Вставка
		if err := s.productRepo.BatchCreate(productsToInsert); err != nil {
			log.Printf("[IMPORT] DB Error: %v", err) // ЛОГ: Критическая ошибка БД
			return nil, fmt.Errorf("database batch insert error: %w", err)
		}
	}

	response.TotalProcessed = response.SuccessCount + response.FailedCount

	log.Printf("[IMPORT] Finished in %v. Success: %d, Failed: %d",
		time.Since(startTime), response.SuccessCount, response.FailedCount)

	return response, nil
}
