import api from '../gateway'

export type OrderDto = {
  id: string
  user_id: string
  restaurant_id: string
  status: string
  courier_id?: string
}

export type OrdersResponse = {
  orders: OrderDto[]
}

const assertNumericId = (userId: string, fnName: string): void => {
  if (!userId || !/^\d+$/.test(userId.trim())) {
    throw new Error(`${fnName}: userId must be numeric, got "${userId}"`)
  }
}

export const createOrder = async (data: { user_id: string; restaurant_id: string }) => {
  const response = await api.post<{ order?: OrderDto; id?: string; order_id?: string }>('/api/orders', data)
  return response.data
}

export const addOrderItem = async (
  orderId: string,
  data: { item_id: string; name: string; quantity: number; price: number },
) => {
  const response = await api.post(`/api/orders/${orderId}/items`, data)
  return response.data
}

export const getOrderById = async (id: string) => {
  const response = await api.get(`/api/orders/${id}`)
  return response.data
}

export const listUserOrders = async (userId: string): Promise<OrdersResponse> => {
  assertNumericId(userId, 'listUserOrders')
  const response = await api.get<OrdersResponse>(`/api/orders/user/${userId}`)
  return { orders: response.data?.orders ?? [] }
}

export const cancelOrder = async (orderId: string) => {
  const response = await api.post(`/api/orders/${orderId}/cancel`)
  return response.data
}
