package repository

import (
	"context"
	"database/sql"
	"log"

	"github.com/RushilHKC/grpcSimulator/backend/Order/internal/model"
)

type OrdersRepo interface {
	CreateOrder(ctx context.Context, ord *model.Order, ord_items *model.OrderItems) error
}

var _ OrdersRepo = (*OrderRepository)(nil)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) CreateOrder(ctx context.Context, ord *model.Order, ord_items *model.OrderItems) error {
	query := `
	INSERT INTO order(
	id,
	userid,
	status,
	totalAmount,
	currency,
	)
	values($1,$2,$3,$4,$5)`

	_, err := r.db.ExecContext(ctx, query, ord.Id, ord.UserId, ord.Status, ord.TotalAmount, ord.Currency)

	if err != nil {
		log.Println("Order Creation failed: ", err)
		return err
	}

	_, err = r.db.ExecContext(ctx, query, ord_items.Id, ord_items.OrderId, ord_items.ProductId)

	if err != nil {
		log.Println("Order creation failed: ", err)
		return err
	}

	return nil
}
