export type Payment = {
  payment_id: string;
  order_id: string;
  user_id: string;
  amount: number;
  currency: string;
  status: string;
};
