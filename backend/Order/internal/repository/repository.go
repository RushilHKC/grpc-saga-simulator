package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/RushilHKC/grpcSimulator/backend/Order/internal/model"
)

type OrdersRepo interface {
	CreateOrder(ctx context.Context, ord *model.Order, ord_items []model.OrderItems) error
	SetOrderStauts(ctx context.Context, tx *sql.Tx, ord *model.Order, newStatus string, oldStatus *string, reason string) error
	fetchOrderStatus(ctx context.Context, ord_id int) error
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

	//Query to INSERT order in Order table
	orderQuery := `
	INSERT INTO order(
	id,
	userid,
	status,
	totalAmount,
	currency
	)
	values($1,$2,$3,$4,$5)`

	_, err = tx.ExecContext(ctx, orderQuery, ord.Id, ord.UserId, ord.Status, ord.TotalAmount, ord.Currency)

	if err != nil {
		log.Printf("Error inserting order %v in DB: %v", ord.Id, err)
		return err
	}

	//Query to insert order items
	itemsQuery := `
	INSERT INTO order_items(
	ord_id,
	id,
	prod_id,
	prod_name,
	quantity,
	unitPrice,
	currency,
	total_price)
	values($1,$2,$3,$4,$5,$6,$7,$8)`

	//Use Prepare context for Executing same statment multiple times with different values
	stmt, err := tx.PrepareContext(ctx, itemsQuery)

	if err != nil {
		fmt.Println("Error in preparing context for order Items", err)
		return err
	}
	defer stmt.Close()

	for _, item := range ord_items {
		if _, err := stmt.ExecContext(ctx, ord.Id, item.Id, item.ProductId, item.ProductName, item.Quantity, item.UnitPrice, item.Currency, item.TotalPrice); err != nil {
			fmt.Println("Error inserting order item in DB", err)
			return err
		}
	}

	//Update Status History table
	reason := "NEW ORDER CREATED"
	err = r.SetOrderStauts(ctx, tx, ord, "ORDER_CREATED", nil, reason)
	if err != nil {
		fmt.Println("Error setting order status in the history table: ", err)
		return err
	}

	return tx.Commit()
}

func (r *OrderRepository) SetOrderStauts(ctx context.Context, tx *sql.Tx, ord *model.Order, newStatus string, oldStatus *string, reason string) error {
	//Query for setting order status
	query := `
	INSERT INTO order_status_history(
	order_id,
	old_status,
	new_status,
	reason)
	values($1,$2,$3,$4)`

	//single use query statement
	_, err := tx.ExecContext(ctx, query, ord.Id, oldStatus, newStatus, reason)

	return err
}

func (r *OrderRepository) fetchOrderStatus(ctx context.Context, ord_id int) error {
	//query for fetching order status
	query := `
	SELECT new_status FROM order_status_history 
	WHERE order_id=$1`

	var status string

	err := r.db.QueryRowContext(ctx, query, ord_id).Scan(status)

	//Error handling
	if err == sql.ErrNoRows {
		fmt.Println("Order not present in DB for order :", ord_id)
		return err
	}

	return nil
}
