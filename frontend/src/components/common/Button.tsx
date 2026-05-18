type ButtonProps = {
  label: string;
  href?: string;
  variant?: "primary" | "ghost";
};

const Button = ({ label, href, variant = "primary" }: ButtonProps) => {
  if (href) {
    return (
      <a className={`btn btn-${variant}`} href={href}>
        {label}
      </a>
    );
  }

  return <button className={`btn btn-${variant}`}>{label}</button>;
};

export default Button;
