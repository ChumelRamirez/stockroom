package io.github.chumelramirez.stockroom.orders.order;

import io.github.chumelramirez.stockroom.orders.inventory.InventoryClient;
import io.github.chumelramirez.stockroom.orders.inventory.InventoryException;
import io.github.chumelramirez.stockroom.orders.inventory.Product;
import java.time.Clock;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.NoSuchElementException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;

/**
 * Places and cancels orders. Stock lives in another service with its own
 * database, so there is no shared transaction. Instead each line reserves
 * stock one by one, and if any line fails, the lines already reserved are
 * released again (a compensating action, as in the saga pattern).
 */
@Service
public class OrderService {
    private static final Logger log = LoggerFactory.getLogger(OrderService.class);

    private final OrderRepository orders;
    private final InventoryClient inventory;
    private final Clock clock;

    public OrderService(OrderRepository orders, InventoryClient inventory, Clock clock) {
        this.orders = orders;
        this.inventory = inventory;
        this.clock = clock;
    }

    public record LineRequest(String productId, int quantity) {}

    public Order place(String customerName, List<LineRequest> requested) {
        List<OrderLine> reserved = new ArrayList<>();
        try {
            for (LineRequest req : requested) {
                Product p = inventory.reserve(req.productId(), req.quantity());
                reserved.add(new OrderLine(p.id(), p.sku(), p.name(), req.quantity(), p.priceCents()));
            }
        } catch (InventoryException e) {
            releaseAll(reserved);
            throw e;
        }
        long total = reserved.stream().mapToLong(OrderLine::subtotalCents).sum();
        Order order = new Order(null, customerName.strip(), reserved, total, OrderStatus.PLACED, Instant.now(clock));
        try {
            return orders.save(order);
        } catch (RuntimeException e) {
            releaseAll(reserved);
            throw e;
        }
    }

    public Order cancel(String id) {
        Order order = get(id);
        if (order.status() == OrderStatus.CANCELLED) {
            return order;
        }
        releaseAll(order.lines());
        return orders.save(order.withStatus(OrderStatus.CANCELLED));
    }

    public Order get(String id) {
        return orders.findById(id).orElseThrow(() -> new NoSuchElementException("order not found"));
    }

    public List<Order> list(OrderStatus status) {
        return status == null
                ? orders.findAllByOrderByCreatedAtDesc()
                : orders.findByStatusOrderByCreatedAtDesc(status);
    }

    private void releaseAll(List<OrderLine> lines) {
        for (OrderLine line : lines) {
            try {
                inventory.release(line.productId(), line.quantity());
            } catch (InventoryException e) {
                // In a production system this would go to a retry queue.
                log.error("could not release {} x {}: {}", line.quantity(), line.sku(), e.getMessage());
            }
        }
    }
}
