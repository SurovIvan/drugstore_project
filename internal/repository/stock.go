package repository

import (
	"github.com/SurovIvan/drustore_project/internal/models"
	"gorm.io/gorm"
)

type StockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) *StockRepository {
	return &StockRepository{
		db: db,
	}
}

func (r *StockRepository) GetByID(id uint) (*models.Stock, error) {
	var stock models.Stock
	if err := r.db.First(&stock, id).Error; err != nil {
		return nil, err
	}
	return &stock, nil
}

func (r *StockRepository) GetByIDs(ids []uint) ([]models.Stock, error) {
	var stocks []models.Stock
	if len(ids) == 0 {
		return stocks, nil
	}

	if err := r.db.Where("id IN ?", ids).Find(&stocks).Error; err != nil {
		return nil, err
	}

	return stocks, nil

}

func (r *StockRepository) GetWithProductByIDs(ids []uint) ([]models.StockWithProduct, error) {
	var result []models.StockWithProduct
	if len(ids) == 0 {
		return result, nil
	}

	query := `
	SELECT
	  s.id AS stock_id,
	  s.pharmacy_id,
	  s.product_id,
	  s.price,
	  s.quantity,
	  p.prescription_required
	FROM stock s
	JOIN products p ON p.id = s.product_id
	WHERE s.id IN ?
`

	if err := r.db.Raw(query, ids).Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (r *StockRepository) DecreaseQuantity(stockID uint, delta int) error {
	return r.db.Model(&models.Stock{}).
		Where("id = ? AND quantity >= ?", stockID, delta).
		Update("quantity", gorm.Expr("quantity - ?", delta)).Error
}

func (r *StockRepository) GetByPharmacy(pharmacyID uint) ([]models.Stock, error) {
	var stocks []models.Stock
	err := r.db.
		Where("pharmacy_id = ?", pharmacyID).
		Order("product_id").
		Find(&stocks).Error
	return stocks, err
}

func (r *StockRepository) UpdateFields(id, pharmacyID uint, price *float64, quantity *int) error {
	tx := r.db.Model(&models.Stock{}).Where("id = ? AND pharmacy_id = ?", id, pharmacyID)

	updates := map[string]interface{}{}
	if price != nil {
		updates["price"] = *price
	}
	if quantity != nil {
		updates["quantity"] = *quantity
	}
	if len(updates) == 0 {
		return nil
	}

	return tx.Updates(updates).Error
}

func (r *StockRepository) CreateForPharmacy(pharmacyID uint, stock *models.Stock) error {
	stock.PharmacyID = pharmacyID
	return r.db.Create(stock).Error
}
