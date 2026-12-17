import { Component, computed, inject } from '@angular/core';
import { InventoryApi } from '../../api/inventory-api';
import { LOW_STOCK, errorMessage } from '../../api/models';
import { OrdersApi } from '../../api/orders-api';
import { MoneyPipe } from '../../shared/money.pipe';

@Component({
  selector: 'app-dashboard',
  imports: [MoneyPipe],
  templateUrl: './dashboard.html',
})
export class DashboardPage {
  protected readonly stats = inject(OrdersApi).stats();
  protected readonly products = inject(InventoryApi).products();
  protected readonly lowStock = computed(() => this.products.value().filter((p) => p.stock <= LOW_STOCK));
  protected readonly message = errorMessage;
}
