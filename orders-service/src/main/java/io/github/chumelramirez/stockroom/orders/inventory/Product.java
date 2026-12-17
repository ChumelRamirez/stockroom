package io.github.chumelramirez.stockroom.orders.inventory;

/** The fields the orders service needs from the inventory service. */
public record Product(String id, String sku, String name, long priceCents, long stock) {}
