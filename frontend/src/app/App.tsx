import { BrowserRouter, Route, Routes } from "react-router-dom";
import AppLayout from "./layout/AppLayout";
import Home from "../pages/Home";
import OrderList from "../pages/orders/OrderList";
import PaymentMethods from "../pages/payments/PaymentMethods";
import RestaurantList from "../pages/restaurants/RestaurantList";
import Login from "../pages/auth/Login";

const App = () => {
  return (
    <BrowserRouter>
      <AppLayout>
        <Routes>
          <Route path="/" element={<Home />} />
          <Route path="/orders" element={<OrderList />} />
          <Route path="/payments" element={<PaymentMethods />} />
          <Route path="/restaurants" element={<RestaurantList />} />
          <Route path="/auth/login" element={<Login />} />
        </Routes>
      </AppLayout>
    </BrowserRouter>
  );
};

export default App;
