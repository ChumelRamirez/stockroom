import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { InventoryApi } from '../api/inventory-api';
import { LOW_STOCK, Product, errorMessage } from '../api/models';
import { MoneyPipe } from '../shared/money.pipe';

@Component({
  selector: 'app-products',
  imports: [ReactiveFormsModule, MoneyPipe],
  template: `
    <h1>Inventory</h1>

    <form class="card form-grid" [formGroup]="form" (ngSubmit)="save()">
      <h2>{{ editingId() ? 'Edit product' : 'New product' }}</h2>
      <label>SKU <input formControlName="sku" placeholder="KB-001" /></label>
      <label>Name <input formControlName="name" placeholder="Mechanical keyboard" /></label>
      <label>Price (USD) <input formControlName="price" type="number" min="0" step="0.01" /></label>
      <label>Stock <input formControlName="stock" type="number" min="0" step="1" /></label>
      <div class="actions">
        <button type="submit" [disabled]="form.invalid || busy()">Save</button>
        @if (editingId()) {
          <button type="button" class="secondary" (click)="reset()">Cancel</button>
        }
      </div>
      @if (error()) {
        <p class="error">{{ error() }}</p>
      }
    </form>

    @if (products.isLoading()) {
      <p class="muted">Loading…</p>
    } @else if (products.error()) {
      <p class="error">Could not load products: {{ message(products.error()) }}</p>
    } @else {
      <table>
        <thead>
          <tr><th>SKU</th><th>Name</th><th class="num">Price</th><th class="num">Stock</th><th></th></tr>
        </thead>
        <tbody>
          @for (p of products.value(); track p.id) {
            <tr>
              <td><code>{{ p.sku }}</code></td>
              <td>{{ p.name }}</td>
              <td class="num">{{ p.priceCents | money }}</td>
              <td class="num">
                <span class="badge" [class.low]="p.stock <= lowStock" [class.out]="p.stock === 0">{{ p.stock }}</span>
              </td>
              <td class="row-actions">
                <button class="link" (click)="edit(p)">Edit</button>
                <button class="link danger" (click)="remove(p)">Delete</button>
              </td>
            </tr>
          } @empty {
            <tr><td colspan="5" class="muted">No products yet. Add one above.</td></tr>
          }
        </tbody>
      </table>
    }
  `,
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
