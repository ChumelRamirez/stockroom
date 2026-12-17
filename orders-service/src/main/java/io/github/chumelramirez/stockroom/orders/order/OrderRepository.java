package io.github.chumelramirez.stockroom.orders.order;

import java.util.List;
import org.springframework.data.mongodb.repository.MongoRepository;

/** Spring Data derives the queries from the method names. */
public interface OrderRepository extends MongoRepository<Order, String> {
    List<Order> findAllByOrderByCreatedAtDesc();

    List<Order> findByStatusOrderByCreatedAtDesc(OrderStatus status);
}
