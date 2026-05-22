import api from '../gateway'

export type AddressDto = {
  id: string
  user_id: string
  address: string
  is_default: boolean
}

export type AddressesResponse = {
  addresses: AddressDto[]
}

export type ProfileDto = {
  id: string
  name: string
  email: string
}

export type ProfileResponse = {
  user: ProfileDto
}

const assertNumericId = (userId: string, fnName: string): void => {
  if (!userId || !/^\d+$/.test(userId.trim())) {
    throw new Error(`${fnName}: userId must be numeric, got "${userId}"`)
  }
}

export const getProfile = async (userId: string): Promise<ProfileResponse> => {
  assertNumericId(userId, 'getProfile')
  const response = await api.get<ProfileResponse>(`/api/users/${userId}`)
  return response.data
}

export const listAddresses = async (userId: string): Promise<AddressesResponse> => {
  assertNumericId(userId, 'listAddresses')
  const response = await api.get<AddressesResponse>(`/api/users/${userId}/addresses`)
  return { addresses: response.data?.addresses ?? [] }
}

export const addAddress = async (userId: string, address: string): Promise<unknown> => {
  assertNumericId(userId, 'addAddress')
  const response = await api.post(`/api/users/${userId}/addresses`, { address })
  return response.data
}

export const deleteAddress = async (addressId: string): Promise<unknown> => {
  const response = await api.delete(`/api/users/addresses/${addressId}`)
  return response.data
}
