import { DatePipe } from '@angular/common';
import { Component, computed, inject, signal } from '@angular/core';
import { FormArray, FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { InventoryApi } from '../api/inventory-api';
import { Order, errorMessage } from '../api/models';
import { OrdersApi } from '../api/orders-api';
import { MoneyPipe } from '../shared/money.pipe';

@Component({
  selector: 'app-orders',
  imports: [ReactiveFormsModule, MoneyPipe, DatePipe],
  template: `
    <h1>Orders</h1>

    <form class="card" [formGroup]="form" (ngSubmit)="place()">
      <h2>Place an order</h2>
      <label>Customer <input formControlName="customerName" placeholder="Ada Lovelace" /></label>
      <div formArrayName="lines">
        @for (line of lines.controls; track line; let i = $index) {
          <div class="line" [formGroupName]="i">
            <select formControlName="productId" aria-label="Product">
              <option value="" disabled>Choose a product</option>
              @for (p of products.value(); track p.id) {
                <option [value]="p.id" [disabled]="p.stock === 0">
                  {{ p.name }} ({{ p.priceCents | money }}, {{ p.stock }} in stock)
                </option>
              }
            </select>
            <input formControlName="quantity" type="number" min="1" aria-label="Quantity" />
            @if (lines.length > 1) {
              <button type="button" class="link danger" (click)="lines.removeAt(i)">Remove</button>
            }
          </div>
        }
      </div>
      <div class="actions">
        <button type="button" class="secondary" (click)="addLine()">Add line</button>
        <button type="submit" [disabled]="form.invalid || busy()">Place order</button>
      </div>
      @if (error()) {
        <p class="error">{{ error() }}</p>
      }
    </form>

    <div class="filters">
      @for (f of filters; track f) {
        <button class="chip" [class.active]="filter() === f" (click)="filter.set(f)">{{ f }}</button>
      }
    </div>

    <table>
      <thead>
        <tr><th>Date</th><th>Customer</th><th>Items</th><th class="num">Total</th><th>Status</th><th></th></tr>
      </thead>
      <tbody>
        @for (o of visible(); track o.id) {
          <tr [class.cancelled]="o.status === 'CANCELLED'">
            <td>{{ o.createdAt | date: 'short' }}</td>
            <td>{{ o.customerName }}</td>
            <td>
              @for (l of o.lines; track l.productId) {
                <div>{{ l.quantity }} × {{ l.name }}</div>
              }
            </td>
            <td class="num">{{ o.totalCents | money }}</td>
            <td><span class="status" [attr.data-status]="o.status">{{ o.status }}</span></td>
            <td>
              @if (o.status === 'PLACED') {
                <button class="link danger" (click)="cancel(o)">Cancel</button>
              }
            </td>
          </tr>
        } @empty {
          <tr><td colspan="6" class="muted">No orders.</td></tr>
        }
      </tbody>
    </table>
  `,
})
export class OrdersPage {
  private readonly api = inject(OrdersApi);
  private readonly fb = inject(FormBuilder).nonNullable;
  protected readonly orders = this.api.orders();
  protected readonly products = inject(InventoryApi).products();
  protected readonly busy = signal(false);
  protected readonly error = signal('');

  protected readonly filters = ['ALL', 'PLACED', 'CANCELLED'] as const;
  protected readonly filter = signal<(typeof this.filters)[number]>('ALL');
  protected readonly visible = computed(() => {
    const f = this.filter();
    return f === 'ALL' ? this.orders.value() : this.orders.value().filter((o) => o.status === f);
  });

  protected readonly form = this.fb.group({
    customerName: ['', [Validators.required, Validators.maxLength(100)]],
    lines: this.fb.array([this.newLine()]),
  });

  get lines(): FormArray {
    return this.form.controls.lines;
  }

  private newLine() {
    return this.fb.group({
      productId: ['', Validators.required],
      quantity: [1, [Validators.required, Validators.min(1)]],
    });
  }

  addLine() {
    this.lines.push(this.newLine());
  }

  place() {
    this.busy.set(true);
    this.error.set('');
    this.api.place(this.form.getRawValue()).subscribe({
      next: () => {
        this.busy.set(false);
        this.form.reset();
        this.lines.clear();
        this.addLine();
        this.refresh();
      },
      error: (err) => {
        this.busy.set(false);
        this.error.set(errorMessage(err));
      },
    });
  }

  cancel(o: Order) {
    this.api.cancel(o.id).subscribe({
      next: () => this.refresh(),
      error: (err) => this.error.set(errorMessage(err)),
    });
  }

  private refresh() {
    this.orders.reload();
    this.products.reload(); // stock levels changed
  }
}
