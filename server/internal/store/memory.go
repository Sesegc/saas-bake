package store

import "sync"

type Order struct {
	OrderNo    string  `json:"orderNo"`
	StoreID    uint    `json:"storeId"`
	Scene      string  `json:"scene"`
	PayMethod  string  `json:"payMethod"`
	OriginAmt  float64 `json:"originAmt"`
	Discount   float64 `json:"discount"`
	PaidAmt    float64 `json:"paidAmt"`
	Refunded   bool    `json:"refunded"`
	RefundNote string  `json:"refundNote,omitempty"`
}

type Memory struct {
	mu     sync.RWMutex
	orders []Order
}

func NewMemory() *Memory {
	return &Memory{orders: make([]Order, 0, 64)}
}

func (m *Memory) CreateOrder(order Order) Order {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.orders = append(m.orders, order)
	return order
}

func (m *Memory) ListOrders() []Order {
	m.mu.RLock()
	defer m.mu.RUnlock()
	resp := make([]Order, len(m.orders))
	copy(resp, m.orders)
	return resp
}

func (m *Memory) RefundOrder(orderNo, reason string) (Order, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.orders {
		if m.orders[i].OrderNo == orderNo {
			m.orders[i].Refunded = true
			m.orders[i].RefundNote = reason
			return m.orders[i], true
		}
	}
	return Order{}, false
}
