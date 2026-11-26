package repository

import (
	"context"
	"database/sql"
	"fmt"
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

func (r *OrderRepository) CreateOrder(ctx context.Context, ord *model.Order, ord_items []model.OrderItems) error {
	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		fmt.Println("Error creating transaction for create order: ", err)
		return err
	}

	defer tx.Rollback()

	orderQuery := `
	INSERT INTO order(
	id,
	userid,
	status,
	totalAmount,
	currency,
	)
	values($1,$2,$3,$4,$5)`

	_, err = r.db.ExecContext(ctx, orderQuery, ord.Id, ord.UserId, ord.Status, ord.TotalAmount, ord.Currency)

	if err != nil {
		log.Println("Order Creation failed: ", err)
		return err
	}

	itemsQuery := `
	INSERT INTO ORDER ITEMS(
	ord_id,
	id,
	prod_id,
	prod_name,
	quantity,
	unitPrice,
	currency,
	total_price)`

	stmt, err := tx.PrepareContext(ctx, itemsQuery)

	if err != nil {
		fmt.Println("Error in preparing context for order Items", err)
	}
	defer stmt.Close()

	for _, item := range ord_items {
		if _, err := stmt.ExecContext(ctx, ord.Id, item.Id, item.ProductId, item.ProductName, item.Quantity, item.UnitPrice, item.Currecy, item.TotalPrice); err != nil {
			fmt.Println("Error inserting order item in DB", err)
		}
	}

	return tx.Commit()
}
