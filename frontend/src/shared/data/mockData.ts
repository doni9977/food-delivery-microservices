export interface Restaurant {
  id: string
  name: string
  rating: string
  eta: string
  tag: string
  accent: string      // CSS gradient string — used for cover photo
  description: string
  category: string
}

export interface MenuItem {
  id: string
  name: string
  desc: string
  weight: string
  price: number
  color: string       // CSS gradient string — used for item photo placeholder
}

export interface MenuSection {
  title: string
  items: MenuItem[]
}

export const restaurants: Restaurant[] = [
  {
    id: '1',
    name: 'Smash & Fire',
    rating: '4.8',
    eta: '20–35 мин',
    tag: 'Бургеры • от 1500 ₸',
    accent: 'linear-gradient(135deg, #ffdd9b 0%, #ff7a18 55%, #ff4d4d 100%)',
    description: 'Премиальные смэш-бургеры из свежей говядины с фермерскими ингредиентами',
    category: 'Бургеры',
  },
  {
    id: '2',
    name: 'Kyoto Street',
    rating: '4.7',
    eta: '30–45 мин',
    tag: 'Суши • от 1900 ₸',
    accent: 'linear-gradient(135deg, #b6f2ff 0%, #7b8cff 45%, #f7a7ff 100%)',
    description: 'Аутентичная японская кухня: свежая рыба, рис премиум-класса и точность в каждой детали',
    category: 'Суши',
  },
  {
    id: '3',
    name: 'Giallo Pizza',
    rating: '4.9',
    eta: '25–40 мин',
    tag: 'Пицца • от 2000 ₸',
    accent: 'linear-gradient(135deg, #ffe29f 0%, #ffb347 55%, #ff7b00 100%)',
    description: 'Неаполитанская пицца на дровяной печи. Тесто выдерживается 72 часа',
    category: 'Пицца',
  },
  {
    id: '4',
    name: 'Green Habit',
    rating: '4.6',
    eta: '15–25 мин',
    tag: 'Здоровое • от 1300 ₸',
    accent: 'linear-gradient(135deg, #b5f7c2 0%, #60d394 55%, #2aa876 100%)',
    description: 'Здоровое питание без компромиссов — суперфуды и органические ингредиенты',
    category: 'Здоровое',
  },
]

export const menus: Record<string, MenuSection[]> = {
  '1': [
    {
      title: 'Популярное',
      items: [
        { id: '1-1', name: 'Дабл чизбургер', desc: 'Говядина, чеддер, фирменный соус, огурцы, лук', weight: '350 г', price: 2500, color: 'linear-gradient(135deg, #fde68a, #fdba74 50%, #fda4af)' },
        { id: '1-2', name: 'Куриный хот-боул', desc: 'Киноа, курица гриль, овощи, соус тахини', weight: '320 г', price: 2200, color: 'linear-gradient(135deg, #fed7aa, #fcd34d 50%, #fde68a)' },
      ],
    },
    {
      title: 'Горячее',
      items: [
        { id: '1-3', name: 'Стейк тар-тар', desc: 'Премиум говядина, специи, трюфельное масло', weight: '280 г', price: 3400, color: 'linear-gradient(135deg, #fecaca, #fda4af 50%, #f9a8d4)' },
        { id: '1-4', name: 'Сливочная паста', desc: 'Пармезан, шпинат, сливочный соус', weight: '310 г', price: 2700, color: 'linear-gradient(135deg, #fef3c7, #fef08a 50%, #fcd34d)' },
      ],
    },
    {
      title: 'Напитки',
      items: [
        { id: '1-5', name: 'Лимонад юдзу', desc: 'Юдзу, имбирь, мята, газированная вода', weight: '400 мл', price: 900, color: 'linear-gradient(135deg, #fef08a, #d9f99d 50%, #bbf7d0)' },
        { id: '1-6', name: 'Малиновый смузи', desc: 'Малина, банан, кокосовое молоко', weight: '350 мл', price: 1100, color: 'linear-gradient(135deg, #fbcfe8, #fda4af 50%, #fecaca)' },
      ],
    },
  ],
  '2': [
    {
      title: 'Роллы',
      items: [
        { id: '2-1', name: 'Дракон', desc: 'Угорь, авокадо, огурец, икра тобико', weight: '300 г', price: 3200, color: 'linear-gradient(135deg, #bae6fd, #a5b4fc 50%, #c4b5fd)' },
        { id: '2-2', name: 'Филадельфия', desc: 'Лосось, сливочный сыр, огурец', weight: '280 г', price: 2900, color: 'linear-gradient(135deg, #bae6fd, #93c5fd 50%, #a5b4fc)' },
        { id: '2-3', name: 'Ролл Спайси', desc: 'Тунец, огурец, острый майонез, кунжут', weight: '260 г', price: 2600, color: 'linear-gradient(135deg, #fed7aa, #fbcfe8 50%, #fda4af)' },
      ],
    },
    {
      title: 'Сашими',
      items: [
        { id: '2-4', name: 'Лосось x5', desc: 'Свежий атлантический лосось', weight: '150 г', price: 2100, color: 'linear-gradient(135deg, #fed7aa, #fde68a 50%, #fecdd3)' },
        { id: '2-5', name: 'Тунец x5', desc: 'Голубой тунец высшего сорта', weight: '150 г', price: 2400, color: 'linear-gradient(135deg, #fecaca, #f9a8d4 50%, #fda4af)' },
      ],
    },
  ],
  '3': [
    {
      title: 'Классика',
      items: [
        { id: '3-1', name: 'Маргарита', desc: 'Томатный соус San Marzano, моцарелла фиор ди латте, базилик', weight: '400 г', price: 2400, color: 'linear-gradient(135deg, #fef08a, #fcd34d 50%, #fdba74)' },
        { id: '3-2', name: 'Пеперони', desc: 'Томатный соус, моцарелла, пикантная пеперони', weight: '450 г', price: 2800, color: 'linear-gradient(135deg, #fecaca, #fdba74 50%, #fde68a)' },
      ],
    },
    {
      title: 'Фирменные',
      items: [
        { id: '3-3', name: 'Тартуфо Бьянка', desc: 'Белый соус, грибы, трюфельное масло, пармезан', weight: '420 г', price: 3600, color: 'linear-gradient(135deg, #fef3c7, #fef08a 50%, #fcd34d)' },
        { id: '3-4', name: '4 Формаджи', desc: 'Моцарелла, горгонзола, пармезан, рикотта', weight: '440 г', price: 3200, color: 'linear-gradient(135deg, #fef08a, #fde68a 50%, #fed7aa)' },
      ],
    },
  ],
  '4': [
    {
      title: 'Боулы',
      items: [
        { id: '4-1', name: 'Green Power Bowl', desc: 'Шпинат, авокадо, эдамаме, киноа, тыквенные семечки', weight: '380 г', price: 2300, color: 'linear-gradient(135deg, #a7f3d0, #86efac 50%, #5eead4)' },
        { id: '4-2', name: 'Протеиновый боул', desc: 'Куриная грудка, бурый рис, брокколи, хумус', weight: '420 г', price: 2600, color: 'linear-gradient(135deg, #d9f99d, #bbf7d0 50%, #6ee7b7)' },
      ],
    },
    {
      title: 'Салаты',
      items: [
        { id: '4-3', name: 'Цезарь с лососем', desc: 'Романо, лосось, пармезан, крутоны, фирменный соус', weight: '300 г', price: 2900, color: 'linear-gradient(135deg, #bbf7d0, #99f6e4 50%, #a5f3fc)' },
        { id: '4-4', name: 'Детокс боул', desc: 'Свёкла, морковь, огурец, микрозелень, кунжутная заправка', weight: '280 г', price: 1900, color: 'linear-gradient(135deg, #fbcfe8, #f5d0fe 50%, #e9d5ff)' },
      ],
    },
  ],
}

export const promos = [
  { title: 'Скидка 20%', subtitle: 'на бургеры до пятницы', emoji: '🍔', color: 'linear-gradient(135deg, #fcd34d, #fb923c 50%, #fb7185)' },
  { title: 'Новинки недели', subtitle: 'добавили 12 меню', emoji: '🆕', color: 'linear-gradient(135deg, #6ee7b7, #bef264 50%, #fcd34d)' },
  { title: 'Бесплатная доставка', subtitle: 'от 3000 ₸', emoji: '🛵', color: 'linear-gradient(135deg, #7dd3fc, #a5b4fc 50%, #c4b5fd)' },
]

export const categories = [
  { emoji: '🍔', label: 'Бургеры' },
  { emoji: '🍣', label: 'Суши' },
  { emoji: '🍕', label: 'Пицца' },
  { emoji: '🥗', label: 'Здоровое' },
  { emoji: '🌯', label: 'Фаст гриль' },
  { emoji: '🍜', label: 'Лапша' },
]
