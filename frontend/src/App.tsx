import { BrowserRouter, Route, Routes } from 'react-router-dom'
import Home from './pages/Home'
import Restaurant from './pages/restaurants/Restaurant'
import Checkout from './pages/orders/Checkout'
import Tracking from './pages/orders/Tracking'
import Profile from './pages/Profile'

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/restaurant/:id" element={<Restaurant />} />
        <Route path="/checkout" element={<Checkout />} />
        <Route path="/tracking/:orderId" element={<Tracking />} />
        <Route path="/profile" element={<Profile />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App
