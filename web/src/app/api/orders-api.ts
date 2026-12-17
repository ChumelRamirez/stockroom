import { HttpClient, httpResource } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Order, OrderStats, PlaceOrder } from './models';

/** Calls the Java orders service (routed under /api/orders). */
@Injectable({ providedIn: 'root' })
export class OrdersApi {
  private readonly http = inject(HttpClient);

  orders() {
    return httpResource<Order[]>(() => '/api/orders', { defaultValue: [] });
  }

  stats() {
    return httpResource<OrderStats>(() => '/api/orders/stats?top=5');
  }

  place(order: PlaceOrder) {
    return this.http.post<Order>('/api/orders', order);
  }

  cancel(id: string) {
    return this.http.post<Order>(`/api/orders/${id}/cancel`, {});
  }
}
