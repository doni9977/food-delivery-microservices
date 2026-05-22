import { create } from 'zustand'

export interface CartItem {
  id: string
  name: string
  price: number
  quantity: number
}

interface CartStore {
  items: CartItem[]
  restaurantId: string | null
  restaurantName: string
  addItem: (item: Omit<CartItem, 'quantity'>, restaurantId: string, restaurantName: string) => void
  removeItem: (id: string) => void
  clearCart: () => void
}

export const useCart = create<CartStore>((set, get) => ({
  items: [],
  restaurantId: null,
  restaurantName: '',

  addItem: (item, restaurantId, restaurantName) => {
    const { items, restaurantId: currRestId } = get()
    if (currRestId && currRestId !== restaurantId) {
      set({ items: [{ ...item, quantity: 1 }], restaurantId, restaurantName })
      return
    }
    const existing = items.find((i) => i.id === item.id)
    if (existing) {
      set({ items: items.map((i) => i.id === item.id ? { ...i, quantity: i.quantity + 1 } : i) })
    } else {
      set({ items: [...items, { ...item, quantity: 1 }], restaurantId, restaurantName })
    }
  },

  removeItem: (id) => {
    const { items } = get()
    const existing = items.find((i) => i.id === id)
    if (!existing) return
    if (existing.quantity <= 1) {
      const newItems = items.filter((i) => i.id !== id)
      set({ items: newItems, ...(newItems.length === 0 && { restaurantId: null, restaurantName: '' }) })
    } else {
      set({ items: items.map((i) => i.id === id ? { ...i, quantity: i.quantity - 1 } : i) })
    }
  },

  clearCart: () => set({ items: [], restaurantId: null, restaurantName: '' }),
}))
