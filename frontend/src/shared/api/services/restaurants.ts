import api from '../gateway'

export type RestaurantDto = {
	id: number
	name: string
	address: string
	rating: number
}

export type RestaurantsResponse = {
	restaurants: RestaurantDto[]
}

export type RestaurantResponse = {
	restaurant: RestaurantDto
}

export type MenuItemDto = {
	id: number
	restaurant_id: number
	name: string
	price: number
}

export type MenuResponse = {
	items: MenuItemDto[]
}

export const getRestaurants = async (limit: number = 10, offset: number = 0) => {
	const response = await api.get<RestaurantsResponse>('/api/restaurants', {
		params: { limit, offset },
	})
	return response.data
}

export const searchRestaurants = async (query: string) => {
	const response = await api.get<RestaurantsResponse>('/api/restaurants/search', {
		params: { query },
	})
	return response.data
}

export const getRestaurantById = async (id: string) => {
	const response = await api.get<RestaurantResponse>(`/api/restaurants/${id}`)
	return response.data
}

export const getRestaurantMenu = async (id: string) => {
	const response = await api.get<MenuResponse>(`/api/restaurants/${id}/menu`)
	return response.data
}
