package io.github.chumelramirez.stockroom.orders.order;

import java.time.Instant;
import java.util.List;
import org.springframework.data.annotation.Id;
import org.springframework.data.mongodb.core.index.Indexed;
import org.springframework.data.mongodb.core.mapping.Document;

/**
 * An order is stored as one MongoDB document with its line items embedded.
 * Embedding fits here: items are always read with their order and never on their own.
 * Name and price are copied from inventory at order time, so later price
 * changes don't rewrite history.
 */
@Document("orders")
public record Order(
        @Id String id,
        String customerName,
        List<OrderLine> lines,
        long totalCents,
        @Indexed OrderStatus status,
        @Indexed Instant createdAt) {

    public Order withStatus(OrderStatus newStatus) {
        return new Order(id, customerName, lines, totalCents, newStatus, createdAt);
    }
}
