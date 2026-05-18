import Button from "../components/common/Button";

const Home = () => {
  return (
    <div className="page">
      <section className="hero">
        <div>
          <h2>Unified control for orders, payments, and restaurants.</h2>
          <p>
            Track operations across services from a single gateway panel. Each
            block below maps directly to the HTTP endpoints.
          </p>
          <div className="hero-actions">
            <Button label="Go to Orders" href="/orders" />
            <Button label="Review Payments" href="/payments" variant="ghost" />
          </div>
        </div>
        <div className="hero-card">
          <p className="card-title">Live Snapshot</p>
          <div className="card-metrics">
            <div>
              <p className="metric">24</p>
              <p className="metric-label">Active Orders</p>
            </div>
            <div>
              <p className="metric">7</p>
              <p className="metric-label">Payments Pending</p>
            </div>
          </div>
          <div className="card-note">
            <span className="pulse" />
            <p>Gateway online, ready for requests.</p>
          </div>
        </div>
      </section>

      <section className="grid">
        <div className="grid-card">
          <h3>Orders</h3>
          <p>Create, update, assign couriers, and manage totals.</p>
          <Button label="Open Orders" href="/orders" />
        </div>
        <div className="grid-card">
          <h3>Payments</h3>
          <p>Intents, methods, refunds, and capture flows.</p>
          <Button label="Open Payments" href="/payments" />
        </div>
        <div className="grid-card">
          <h3>Restaurants</h3>
          <p>Catalog, menu management, reviews, and search.</p>
          <Button label="Open Restaurants" href="/restaurants" />
        </div>
        <div className="grid-card subtle">
          <h3>Users</h3>
          <p>Auth and profile UI will be added next.</p>
          <Button label="Login" href="/auth/login" variant="ghost" />
        </div>
      </section>
    </div>
  );
};

export default Home;
