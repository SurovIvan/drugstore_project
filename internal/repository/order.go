package repository

import (
	"errors"
	"github.com/SurovIvan/drustore_project/internal/models"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) CreateOrder(order *models.Order, items []models.OrderItem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		for i := range items {
			items[i].OrderID = order.ID
		}

		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *OrderRepository) GetOrderWithItems(id uint) (*models.Order, []models.OrderItem, error) {
	var order models.Order
	if err := r.db.Preload("Items").First(&order, id).Error; err != nil {
		return nil, nil, err
	}
	return &order, order.Items, nil
}

func (r *OrderRepository) GetUserOrders(userID uint) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.
		Preload("Items").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&orders).Error

	return orders, err
}

func (r *OrderRepository) GetByPharmacy(pharmacyID uint) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.
		Preload("Items").
		Where("pharmacy_id = ?", pharmacyID).
		Order("created_at DESC").
		Find(&orders).Error
	return orders, err
}

func (r *OrderRepository) UpdateStatus(orderID uint, newStatus models.OrderStatus) error {
	return r.db.Model(&models.Order{}).
		Where("id = ?", orderID).
		Update("status", newStatus).Error
}

func (r *OrderRepository) ConfirmOrderTx(orderID, pharmacyID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var order models.Order
		if err := tx.First(&order, orderID).Error; err != nil {
			return err
		}

		if order.PharmacyID != pharmacyID {
			return errors.New("order belongs to another pharmacy")
		}

		if order.Status != models.OrderStatusCreated {
			return errors.New("only created orders can be confirmed")
		}

		// Загружаем items для списания остатков
		var items []models.OrderItem
		if err := tx.Where("order_id = ?", orderID).Find(&items).Error; err != nil {
			return err
		}

		//уменьшаем остатки
		for _, it := range items {
			res := tx.Table("stock").
				Where("id = ? AND quantity >= ?", it.StockID, it.Quantity).
				Update("quantity", gorm.Expr("quantity - ?", it.Quantity))

			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return errors.New("not enough stock for confirmation")
			}
		}

		//меняем статус
		if err := tx.Model(&models.Order{}).
			Where("id = ?", orderID).
			Update("status", models.OrderStatusConfirmed).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *OrderRepository) CompleteOrderTx(orderID, pharmacyID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var order models.Order
		if err := tx.First(&order, orderID).Error; err != nil {
			return err
		}

		if order.PharmacyID != pharmacyID {
			return errors.New("order belongs to another pharmacy")
		}

		if order.Status != models.OrderStatusConfirmed {
			return errors.New("only confirmed orders can be completed")
		}

		if err := tx.Model(&models.Order{}).
			Where("id = ?", orderID).
			Update("status", models.OrderStatusCompleted).Error; err != nil {
			return err
		}

		return nil
	})
}
