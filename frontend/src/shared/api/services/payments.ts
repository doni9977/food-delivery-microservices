import api from '../gateway'

export const payOrder = async (orderId: string, cardNumber: string) => {
  const response = await api.post('/api/payments', { order_id: orderId, card_number: cardNumber })
  return response.data
}

export const createPaymentIntent = async (data: {
  order_id: string
  user_id: string
  amount: number
  currency: string
}) => {
  const response = await api.post('/api/payments/intents', data)
  return response.data
}

export const addPaymentMethod = async (data: {
  user_id: string
  card_number: string
  exp_month: number
  exp_year: number
  cvc: string
}) => {
  const response = await api.post('/api/payments/methods', data)
  return response.data
}

export const confirmPayment = async (data: { intent_id: string; payment_method_id: string }) => {
  const response = await api.post('/api/payments/confirm', data)
  return response.data
}

export const getPaymentByOrder = async (orderId: string) => {
  const response = await api.get('/api/payments/by-order', { params: { order_id: orderId } })
  return response.data
}

export const getPaymentHistory = async (userId: string, limit = 20, offset = 0) => {
  const response = await api.get('/api/payments/history', { params: { user_id: userId, limit, offset } })
  return response.data
}
