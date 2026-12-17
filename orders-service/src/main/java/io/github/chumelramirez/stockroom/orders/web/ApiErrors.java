package io.github.chumelramirez.stockroom.orders.web;

import io.github.chumelramirez.stockroom.orders.inventory.InventoryException;
import java.util.NoSuchElementException;
import org.springframework.http.HttpStatus;
import org.springframework.http.ProblemDetail;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

/** Turns exceptions into RFC 9457 problem+json responses. */
@RestControllerAdvice
class ApiErrors {
    @ExceptionHandler(NoSuchElementException.class)
    ProblemDetail notFound(NoSuchElementException e) {
        return ProblemDetail.forStatusAndDetail(HttpStatus.NOT_FOUND, e.getMessage());
    }

    @ExceptionHandler(InventoryException.class)
    ProblemDetail inventory(InventoryException e) {
        // Pass 404/409 from inventory straight through; anything else is a gateway problem.
        HttpStatus status = switch (e.status().value()) {
            case 400, 404, 409 -> HttpStatus.valueOf(e.status().value());
            default -> HttpStatus.BAD_GATEWAY;
        };
        return ProblemDetail.forStatusAndDetail(status, e.getMessage());
    }
}
