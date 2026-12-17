import { HttpClient, httpResource } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Product, ProductInput } from './models';

/** Calls the Go inventory service (routed under /api/products). */
@Injectable({ providedIn: 'root' })
export class InventoryApi {
  private readonly http = inject(HttpClient);

  /** A signal-based resource: re-fetch with .reload(). */
  products() {
    return httpResource<Product[]>(() => '/api/products', { defaultValue: [] });
  }

  create(input: ProductInput) {
    return this.http.post<Product>('/api/products', input);
  }

  update(id: string, input: ProductInput) {
    return this.http.put<Product>(`/api/products/${id}`, input);
  }

  delete(id: string) {
    return this.http.delete<void>(`/api/products/${id}`);
  }
}
