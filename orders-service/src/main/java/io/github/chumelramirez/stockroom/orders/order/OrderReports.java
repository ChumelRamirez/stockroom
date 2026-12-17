package io.github.chumelramirez.stockroom.orders.order;

import static org.springframework.data.mongodb.core.aggregation.Aggregation.group;
import static org.springframework.data.mongodb.core.aggregation.Aggregation.limit;
import static org.springframework.data.mongodb.core.aggregation.Aggregation.match;
import static org.springframework.data.mongodb.core.aggregation.Aggregation.newAggregation;
import static org.springframework.data.mongodb.core.aggregation.Aggregation.project;
import static org.springframework.data.mongodb.core.aggregation.Aggregation.sort;
import static org.springframework.data.mongodb.core.aggregation.Aggregation.unwind;

import org.springframework.data.domain.Sort;
import org.springframework.data.mongodb.core.MongoTemplate;
import org.springframework.data.mongodb.core.aggregation.Aggregation;
import org.springframework.data.mongodb.core.aggregation.ArithmeticOperators;
import org.springframework.data.mongodb.core.query.Criteria;
import org.springframework.stereotype.Component;

/**
 * Reports built with MongoDB aggregation pipelines, which run on the database
 * server instead of loading every order into the JVM.
 */
@Component
public class OrderReports {
    private final MongoTemplate mongo;

    public OrderReports(MongoTemplate mongo) {
        this.mongo = mongo;
    }

    public OrderStats stats(int top) {
        var placed = match(Criteria.where("status").is(OrderStatus.PLACED));

        // { $match } -> { $group: { _id: null, orders: {$sum: 1}, revenue: {$sum: "$totalCents"} } }
        var totals = mongo.aggregate(
                        newAggregation(placed, group().count().as("orders").sum("totalCents").as("revenue")),
                        Order.class, Totals.class)
                .getUniqueMappedResult();

        // { $match } -> { $unwind: "$lines" } -> { $group by sku } -> { $sort } -> { $limit }
        Aggregation topProducts = newAggregation(
                placed,
                unwind("lines"),
                group("lines.sku")
                        .first("lines.name").as("name")
                        .sum("lines.quantity").as("unitsSold")
                        .sum(ArithmeticOperators.Multiply.valueOf("lines.quantity")
                                .multiplyBy("lines.unitPriceCents")).as("revenueCents"),
                sort(Sort.by(Sort.Direction.DESC, "revenueCents")),
                limit(top),
                project("name", "unitsSold", "revenueCents").and("_id").as("sku"));
        var rows = mongo.aggregate(topProducts, Order.class, ProductSales.class).getMappedResults();

        return totals == null
                ? new OrderStats(0, 0, rows)
                : new OrderStats(totals.orders(), totals.revenue(), rows);
    }

    record Totals(long orders, long revenue) {}
}
