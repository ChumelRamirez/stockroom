import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { InventoryApi } from '../../api/inventory-api';
import { LOW_STOCK, Product, errorMessage } from '../../api/models';
import { MoneyPipe } from '../../shared/money.pipe';

@Component({
  selector: 'app-products',
  imports: [ReactiveFormsModule, MoneyPipe],
  templateUrl: './products.html',
})
export class ProductsPage {
  private readonly api = inject(InventoryApi);
  protected readonly products = this.api.products();
  protected readonly lowStock = LOW_STOCK;
  protected readonly editingId = signal<string | null>(null);
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  protected readonly message = errorMessage;

  protected readonly form = inject(FormBuilder).nonNullable.group({
    sku: ['', [Validators.required, Validators.maxLength(32)]],
    name: ['', Validators.required],
    price: [0, [Validators.required, Validators.min(0)]],
    stock: [0, [Validators.required, Validators.min(0)]],
  });

  edit(p: Product) {
    this.editingId.set(p.id);
    this.form.setValue({ sku: p.sku, name: p.name, price: p.priceCents / 100, stock: p.stock });
  }

  reset() {
    this.editingId.set(null);
    this.error.set('');
    this.form.reset();
  }

  save() {
    const v = this.form.getRawValue();
    const input = { sku: v.sku, name: v.name, priceCents: Math.round(v.price * 100), stock: v.stock };
    const id = this.editingId();
    this.busy.set(true);
    (id ? this.api.update(id, input) : this.api.create(input)).subscribe({
      next: () => {
        this.busy.set(false);
        this.reset();
        this.products.reload();
      },
      error: (err) => {
        this.busy.set(false);
        this.error.set(errorMessage(err));
      },
    });
  }

  remove(p: Product) {
    this.api.delete(p.id).subscribe({
      next: () => this.products.reload(),
      error: (err) => this.error.set(errorMessage(err)),
    });
  }
}
