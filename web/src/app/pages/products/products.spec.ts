import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Product } from '../../api/models';
import { ProductsPage } from './products';

const products: Product[] = [
  { id: '1', sku: 'KB-1', name: 'Keyboard', priceCents: 4999, stock: 12, updatedAt: '' },
  { id: '2', sku: 'MS-1', name: 'Mouse', priceCents: 1500, stock: 2, updatedAt: '' },
  { id: '3', sku: 'HD-1', name: 'Headset', priceCents: 8900, stock: 0, updatedAt: '' },
];

describe('ProductsPage', () => {
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [ProductsPage],
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  async function render() {
    const fixture = TestBed.createComponent(ProductsPage);
    // Run change detection so httpResource sends its request. Awaiting
    // whenStable() here would hang: the pending request keeps the app unstable.
    TestBed.tick();
    http.expectOne('/api/products').flush(products);
    await fixture.whenStable();
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('lists products with formatted prices', async () => {
    const el = await render();
    const rows = el.querySelectorAll('tbody tr');
    expect(rows.length).toBe(3);
    expect(rows[0].textContent).toContain('Keyboard');
    expect(rows[0].textContent).toContain('$49.99');
  });

  it('flags low and out-of-stock products', async () => {
    const el = await render();
    const badges = el.querySelectorAll('.badge');
    expect(badges[0].classList).not.toContain('low');
    expect(badges[1].classList).toContain('low');
    expect(badges[2].classList).toContain('out');
  });

  it('sends price in cents when creating a product', async () => {
    const fixture = TestBed.createComponent(ProductsPage);
    // Run change detection so httpResource sends its request. Awaiting
    // whenStable() here would hang: the pending request keeps the app unstable.
    TestBed.tick();
    http.expectOne('/api/products').flush([]);
    await fixture.whenStable();

    fixture.componentInstance['form'].setValue({ sku: 'NEW-1', name: 'Lamp', price: 19.99, stock: 4 });
    fixture.componentInstance.save();

    const req = http.expectOne({ method: 'POST', url: '/api/products' });
    expect(req.request.body).toEqual({ sku: 'NEW-1', name: 'Lamp', priceCents: 1999, stock: 4 });
    req.flush({ ...req.request.body, id: '9', updatedAt: '' });
    TestBed.tick();
    http.expectOne('/api/products').flush([]); // list reloads after saving
  });

  it('shows the server error message', async () => {
    const fixture = TestBed.createComponent(ProductsPage);
    // Run change detection so httpResource sends its request. Awaiting
    // whenStable() here would hang: the pending request keeps the app unstable.
    TestBed.tick();
    http.expectOne('/api/products').flush([]);

    fixture.componentInstance['form'].setValue({ sku: 'KB-1', name: 'Dup', price: 1, stock: 1 });
    fixture.componentInstance.save();
    http
      .expectOne({ method: 'POST', url: '/api/products' })
      .flush({ error: 'a product with this SKU already exists' }, { status: 409, statusText: 'Conflict' });
    await fixture.whenStable();
    fixture.detectChanges();

    expect((fixture.nativeElement as HTMLElement).querySelector('.error')?.textContent).toContain('already exists');
  });
});
