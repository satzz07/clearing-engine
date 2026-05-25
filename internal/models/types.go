package models

import (
	"database/sql/driver"
	"fmt"
)

// OrderSide represents the direction of an order (buy or sell)
type OrderSide string

const (
	OrderSideBuy  OrderSide = "buy"
	OrderSideSell OrderSide = "sell"
)

// Scan implements the sql.Scanner interface
func (os *OrderSide) Scan(value interface{}) error {
	if value == nil {
		return fmt.Errorf("order side cannot be null")
	}

	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("order side must be a string")
	}

	*os = OrderSide(str)
	return nil
}

// Value implements the driver.Valuer interface
func (os OrderSide) Value() (driver.Value, error) {
	return string(os), nil
}

// IsValid checks if the order side is valid
func (os OrderSide) IsValid() bool {
	return os == OrderSideBuy || os == OrderSideSell
}

// OrderType represents the type of order
type OrderType string

const (
	OrderTypeLimit  OrderType = "limit"
	OrderTypeMarket OrderType = "market"
)

// Scan implements the sql.Scanner interface
func (ot *OrderType) Scan(value interface{}) error {
	if value == nil {
		return fmt.Errorf("order type cannot be null")
	}

	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("order type must be a string")
	}

	*ot = OrderType(str)
	return nil
}

// Value implements the driver.Valuer interface
func (ot OrderType) Value() (driver.Value, error) {
	return string(ot), nil
}

// IsValid checks if the order type is valid
func (ot OrderType) IsValid() bool {
	return ot == OrderTypeLimit || ot == OrderTypeMarket
}

// OrderStatus represents the current status of an order
type OrderStatus string

const (
	OrderStatusOpen      OrderStatus = "OPEN"
	OrderStatusPartial   OrderStatus = "PARTIAL"
	OrderStatusFilled    OrderStatus = "FILLED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)

// Scan implements the sql.Scanner interface
func (os *OrderStatus) Scan(value interface{}) error {
	if value == nil {
		return fmt.Errorf("order status cannot be null")
	}

	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("order status must be a string")
	}

	*os = OrderStatus(str)
	return nil
}

// Value implements the driver.Valuer interface
func (os OrderStatus) Value() (driver.Value, error) {
	return string(os), nil
}

// IsValid checks if the order status is valid
func (os OrderStatus) IsValid() bool {
	return os == OrderStatusOpen || os == OrderStatusPartial ||
		os == OrderStatusFilled || os == OrderStatusCancelled
}

// TradeStatus represents the settlement status of a trade
type TradeStatus string

const (
	TradeStatusPending TradeStatus = "PENDING"
	TradeStatusSettled TradeStatus = "SETTLED"
	TradeStatusFailed  TradeStatus = "FAILED"
)

// Scan implements the sql.Scanner interface
func (ts *TradeStatus) Scan(value interface{}) error {
	if value == nil {
		return fmt.Errorf("trade status cannot be null")
	}

	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("trade status must be a string")
	}

	*ts = TradeStatus(str)
	return nil
}

// Value implements the driver.Valuer interface
func (ts TradeStatus) Value() (driver.Value, error) {
	return string(ts), nil
}

// IsValid checks if the trade status is valid
func (ts TradeStatus) IsValid() bool {
	return ts == TradeStatusPending || ts == TradeStatusSettled || ts == TradeStatusFailed
}

// EntryType represents the type of ledger entry (debit or credit)
type EntryType string

const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

// Scan implements the sql.Scanner interface
func (et *EntryType) Scan(value interface{}) error {
	if value == nil {
		return fmt.Errorf("entry type cannot be null")
	}

	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("entry type must be a string")
	}

	*et = EntryType(str)
	return nil
}

// Value implements the driver.Valuer interface
func (et EntryType) Value() (driver.Value, error) {
	return string(et), nil
}

// IsValid checks if the entry type is valid
func (et EntryType) IsValid() bool {
	return et == EntryTypeDebit || et == EntryTypeCredit
}

// Made with Bob
