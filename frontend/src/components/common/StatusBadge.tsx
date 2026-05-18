type StatusBadgeProps = {
  label: string;
  tone?: "success" | "warning" | "neutral";
};

const StatusBadge = ({ label, tone = "neutral" }: StatusBadgeProps) => {
  return <span className={`status-badge tone-${tone}`}>{label}</span>;
};

export default StatusBadge;
