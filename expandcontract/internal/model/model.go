package model

import "time"

type User struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	Phone     string    `db:"phone"`
	CreatedAt time.Time `db:"created_at"`
}

type Order struct {
	ID         int64     `db:"id"`
	UserID     int64     `db:"user_id"`
	MerchantID int64     `db:"merchant_id"`
	TotalCost  int64     `db:"total_cost"`
	Status     string    `db:"status"`
	Address    string    `db:"address"`
	CreatedAt  time.Time `db:"created_at"`
}
