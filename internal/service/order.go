package service

import (
	"errors"
	"time"

	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/models"
	"github.com/SurovIvan/drustore_project/internal/repository"
)

type OrderService struct {
	orders        *repository.OrderRepository
	stock         *repository.StockRepository
	prescriptions *repository.PrescriptionRepository
}

func NewOrderService(orders *repository.OrderRepository, stock *repository.StockRepository, prescriptions *repository.PrescriptionRepository) *OrderService {
	return &OrderService{
		orders:        orders,
		stock:         stock,
		prescriptions: prescriptions,
	}
}

func (s *OrderService) CreateOrder(userID uint, req dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	stockIDs := make([]uint, 0, len(req.Items))
	for _, item := range req.Items {
		stockIDs = append(stockIDs, item.StockID)
	}

	stockRows, err := s.stock.GetWithProductByIDs(stockIDs)
	if err != nil {
		return nil, err
	}

	stockMap := make(map[uint]models.StockWithProduct)
	for _, row := range stockRows {
		stockMap[row.StockID] = row
	}

	var (
		totalAmount float64
		orderItems  []models.OrderItem
	)

	for _, itemReq := range req.Items {
		st, ok := stockMap[itemReq.StockID]
		if !ok {
			return nil, errors.New("stock item not found")
		}

		if st.PharmacyID != req.PharmacyID {
			return nil, errors.New("stock item belongs to another pharmacy")
		}

		if st.Quantity < itemReq.Quantity {
			return nil, errors.New("not enough quantity in stock")
		}

		if st.PrescriptionRequired {
			hasRx, err := s.prescriptions.HasValidPrescription(userID, st.ProductID)
			if err != nil {
				return nil, err
			}
			if !hasRx {
				return nil, errors.New("prescription required for this product")
			}
		}

		lineAmount := float64(itemReq.Quantity) * st.Price
		totalAmount += lineAmount

		orderItems = append(orderItems, models.OrderItem{
			StockID:      st.StockID,
			Quantity:     itemReq.Quantity,
			PriceAtOrder: st.Price,
		})
	}

	now := time.Now()

	order := &models.Order{
		UserID:      userID,
		PharmacyID:  req.PharmacyID,
		Status:      models.OrderStatusCreated,
		TotalAmount: totalAmount,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.orders.CreateOrder(order, orderItems); err != nil {
		return nil, err
	}

	// Формируем ответ DTO
	respItems := make([]dto.OrderItemResponse, 0, len(orderItems))
	for _, it := range orderItems {
		respItems = append(respItems, dto.OrderItemResponse{
			ID:           it.ID,
			StockID:      it.StockID,
			Quantity:     it.Quantity,
			PriceAtOrder: it.PriceAtOrder,
		})
	}

	resp := &dto.OrderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		PharmacyID:  order.PharmacyID,
		Status:      string(order.Status),
		TotalAmount: order.TotalAmount,
		CreatedAt:   order.CreatedAt.Format(time.RFC3339),
		Items:       respItems,
	}

	return resp, nil
}

func (s *OrderService) GetPharmacyOrders(pharmacyID uint) ([]dto.OrderResponse, error) {
	orders, err := s.orders.GetByPharmacy(pharmacyID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.OrderResponse, 0, len(orders))
	for _, o := range orders {
		// Маппинг Items
		itemsDto := make([]dto.OrderItemResponse, 0, len(o.Items))
		for _, it := range o.Items {
			itemsDto = append(itemsDto, dto.OrderItemResponse{
				ID:           it.ID,
				StockID:      it.StockID,
				Quantity:     it.Quantity,
				PriceAtOrder: it.PriceAtOrder,
			})
		}

		result = append(result, dto.OrderResponse{
			ID:          o.ID,
			UserID:      o.UserID,
			PharmacyID:  o.PharmacyID,
			Status:      string(o.Status),
			TotalAmount: o.TotalAmount,
			CreatedAt:   o.CreatedAt.Format(time.RFC3339),
			Items:       itemsDto,
		})
	}

	return result, nil
}

func (s *OrderService) ConfirmOrder(orderID, pharmacyID uint) error {
	return s.orders.ConfirmOrderTx(orderID, pharmacyID)
}

func (s *OrderService) CompleteOrder(orderID, pharmacyID uint) error {
	return s.orders.CompleteOrderTx(orderID, pharmacyID)
}
