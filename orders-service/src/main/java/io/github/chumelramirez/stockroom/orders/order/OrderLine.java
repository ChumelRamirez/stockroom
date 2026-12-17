package io.github.chumelramirez.stockroom.orders.order;

public record OrderLine(String productId, String sku, String name, int quantity, long unitPriceCents) {
    public long subtotalCents() {
        return unitPriceCents * quantity;
    }
}
