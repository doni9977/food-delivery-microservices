package domain

type OrderItem struct {
	ItemID   string
	Name     string
	Quantity int32
	Price    float64
}

type Order struct {
	ID           string
	UserID       string
	RestaurantID string
	Status       string
	Items        []OrderItem
	Total        float64
	CourierID    string
}

type OrderUseCase interface {
	CreateOrder(userID, restaurantID string) (*Order, error)
	GetOrder(orderID string) (*Order, error)
	ListUserOrders(userID string) ([]*Order, error)
	ListRestaurantOrders(restaurantID string) ([]*Order, error)
	UpdateOrderStatus(orderID, status string) (*Order, error)
	CancelOrder(orderID string) (*Order, error)
	AddOrderItem(orderID string, item OrderItem) (*Order, error)
	RemoveOrderItem(orderID, itemID string) (*Order, error)
	CalculateOrderTotal(orderID string) (float64, error)
	AssignCourier(orderID, courierID string) (*Order, error)
}
