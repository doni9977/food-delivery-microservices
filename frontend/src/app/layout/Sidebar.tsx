import { NavLink } from "react-router-dom";

const Sidebar = () => {
  return (
    <aside className="sidebar">
      <div className="sidebar-brand">
        <span className="brand-badge">FOOD</span>
        <div>
          <p className="brand-title">Control Desk</p>
          <p className="brand-sub">Gateway Admin</p>
        </div>
      </div>
      <nav className="sidebar-nav">
        <NavLink to="/" className="nav-link">Overview</NavLink>
        <NavLink to="/orders" className="nav-link">Orders</NavLink>
        <NavLink to="/payments" className="nav-link">Payments</NavLink>
        <NavLink to="/restaurants" className="nav-link">Restaurants</NavLink>
        <NavLink to="/auth/login" className="nav-link">Users</NavLink>
      </nav>
      <div className="sidebar-foot">
        <p className="foot-label">API Gateway</p>
        <p className="foot-value">http://localhost:8080</p>
      </div>
    </aside>
  );
};

export default Sidebar;
