// internal/repository/product.go
package repository

import (
	"database/sql"
	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/models"
	"gorm.io/gorm"
	"strings"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Search(name, category string) ([]dto.ProductResponse, error) {
	query := `
	SELECT
		p.id, p.name, p.inn, p.category_id,
		c.name AS category_name,
		ph.id AS pharmacy_id, ph.name AS pharmacy_name, ph.address,
		s.price, s.quantity, s.id AS stock_id,
		ph.avg_rating, ph.reviews_count
	FROM products p
	JOIN categories c ON p.category_id = c.id
	JOIN stock s ON p.id = s.product_id
	JOIN pharmacies ph ON s.pharmacy_id = ph.id
	WHERE ph.is_active = true AND s.quantity > 0
`

	var args []interface{}
	var conditions []string

	if name != "" {
		conditions = append(conditions, "p.name ILIKE ?")
		args = append(args, "%"+name+"%")
	}
	if category != "" {
		conditions = append(conditions, "c.name ILIKE ?")
		args = append(args, "%"+category+"%")
	}

	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY p.name, ph.name"

	rows, err := r.db.Raw(query, args...).Rows()
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {

		}
	}(rows)

	productMap := make(map[uint]*dto.ProductResponse)
	for rows.Next() {
		var (
			productID, categoryID, pharmacyID                     uint
			productName, inn, categoryName, pharmacyName, address string
			price                                                 float64
			quantity                                              int
			stockID                                               uint
			avgRating                                             *float64
			reviewsCount                                          int
		)

		err := rows.Scan(
			&productID, &productName, &inn, &categoryID,
			&categoryName,
			&pharmacyID, &pharmacyName, &address,
			&price, &quantity, &stockID,
			&avgRating, &reviewsCount,
		)
		if err != nil {
			return nil, err
		}

		if _, exists := productMap[productID]; !exists {
			productMap[productID] = &dto.ProductResponse{
				ID:          productID,
				Name:        productName,
				INN:         inn,
				CategoryID:  categoryID,
				AvailableIn: []dto.PharmacyStockInfo{},
			}
		}

		productMap[productID].AvailableIn = append(productMap[productID].AvailableIn, dto.PharmacyStockInfo{
			StockID:      stockID,
			PharmacyID:   pharmacyID,
			PharmacyName: pharmacyName,
			Address:      address,
			Price:        price,
			Quantity:     quantity,
			AvgRating:    avgRating,
			ReviewsCount: reviewsCount,
		})
	}

	var result []dto.ProductResponse
	for _, p := range productMap {
		result = append(result, *p)
	}
	return result, nil
}

func (r *ProductRepository) BatchCreate(products []models.Product) error {
	result := r.db.CreateInBatches(products, 100)
	return result.Error
}

func (r *ProductRepository) GetCategoryMapHelper() (map[string]uint, error) {
	var categories []models.Category
	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}

	catMap := make(map[string]uint)
	for _, c := range categories {
		catMap[c.Name] = c.ID
	}
	return catMap, nil
}
