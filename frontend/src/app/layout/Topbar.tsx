import StatusBadge from "../../components/common/StatusBadge";

const Topbar = () => {
  return (
    <header className="topbar">
      <div>
        <p className="eyebrow">Food Platform</p>
        <h1 className="topbar-title">Operations Console</h1>
      </div>
      <div className="topbar-actions">
        <StatusBadge label="Gateway" tone="success" />
        <StatusBadge label="gRPC" tone="warning" />
      </div>
    </header>
  );
};

export default Topbar;
