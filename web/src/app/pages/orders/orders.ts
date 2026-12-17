import { DatePipe } from '@angular/common';
import { Component, computed, inject, signal } from '@angular/core';
import { FormArray, FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { InventoryApi } from '../../api/inventory-api';
import { Order, errorMessage } from '../../api/models';
import { OrdersApi } from '../../api/orders-api';
import { MoneyPipe } from '../../shared/money.pipe';

@Component({
  selector: 'app-orders',
  imports: [ReactiveFormsModule, MoneyPipe, DatePipe],
  templateUrl: './orders.html',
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
