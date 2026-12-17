import { Component, computed, inject } from '@angular/core';
import { InventoryApi } from '../api/inventory-api';
import { LOW_STOCK, errorMessage } from '../api/models';
import { OrdersApi } from '../api/orders-api';
import { MoneyPipe } from '../shared/money.pipe';

@Component({
  selector: 'app-dashboard',
  imports: [MoneyPipe],
  template: `
    <h1>Dashboard</h1>
    <section class="tiles">
      <div class="tile">
        <span class="label">Revenue</span>
        <span class="value">{{ stats.value()?.revenueCents | money }}</span>
      </div>
      <div class="tile">
        <span class="label">Orders placed</span>
        <span class="value">{{ stats.value()?.placedOrders ?? 0 }}</span>
      </div>
      <div class="tile">
        <span class="label">Products</span>
        <span class="value">{{ products.value().length }}</span>
      </div>
      <div class="tile" [class.warn]="lowStock().length > 0">
        <span class="label">Low stock</span>
        <span class="value">{{ lowStock().length }}</span>
      </div>
    </section>

    @if (stats.error()) {
      <p class="error">Could not load stats: {{ message(stats.error()) }}</p>
    }

    <h2>Top products by revenue</h2>
    @let top = stats.value()?.topProducts ?? [];
    @if (top.length === 0) {
      <p class="muted">No sales yet. Place an order to see it here.</p>
    } @else {
      <ul class="bars">
        @for (p of top; track p.sku) {
          <li>
            <span class="bar-label">{{ p.name }} <small>{{ p.sku }}</small></span>
            <span class="bar" [style.width.%]="(p.revenueCents / top[0].revenueCents) * 100"></span>
            <span class="bar-value">{{ p.revenueCents | money }} · {{ p.unitsSold }} sold</span>
          </li>
        }
      </ul>
    }

    @if (lowStock().length > 0) {
      <h2>Running low</h2>
      <ul class="plain">
        @for (p of lowStock(); track p.id) {
          <li><strong>{{ p.name }}</strong> ({{ p.sku }}): {{ p.stock }} left</li>
        }
      </ul>
    }
  `,
})
export class DashboardPage {
  protected readonly stats = inject(OrdersApi).stats();
  protected readonly products = inject(InventoryApi).products();
  protected readonly lowStock = computed(() => this.products.value().filter((p) => p.stock <= LOW_STOCK));
  protected readonly message = errorMessage;
}
