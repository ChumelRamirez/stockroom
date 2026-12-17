/** Products at or below this many units are flagged as low stock. */
export const LOW_STOCK = 5;

export interface Product {
  id: string;
  sku: string;
  name: string;
  description?: string;
  priceCents: number;
  stock: number;
  updatedAt: string;
}

export type ProductInput = Omit<Product, 'id' | 'updatedAt'>;

export interface OrderLine {
  productId: string;
  sku: string;
  name: string;
  quantity: number;
  unitPriceCents: number;
}

export type OrderStatus = 'PLACED' | 'CANCELLED';

export interface Order {
  id: string;
  customerName: string;
  lines: OrderLine[];
  totalCents: number;
  status: OrderStatus;
  createdAt: string;
}

export interface PlaceOrder {
  customerName: string;
  lines: { productId: string; quantity: number }[];
}

export interface ProductSales {
  sku: string;
  name: string;
  unitsSold: number;
  revenueCents: number;
}

export interface OrderStats {
  placedOrders: number;
  revenueCents: number;
  topProducts: ProductSales[];
}

/** Pulls a readable message out of an error from either backend. */
export function errorMessage(err: unknown): string {
  const e = err as { error?: { error?: string; detail?: string }; message?: string };
  return e?.error?.detail ?? e?.error?.error ?? e?.message ?? 'Something went wrong';
}
