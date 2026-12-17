package io.github.chumelramirez.stockroom.orders.inventory;

import org.springframework.http.HttpStatusCode;

/** A call to the inventory service failed; status is what it answered, if anything. */
public class InventoryException extends RuntimeException {
    private final HttpStatusCode status;

    public InventoryException(String message, HttpStatusCode status) {
        super(message);
        this.status = status;
    }

    public HttpStatusCode status() {
        return status;
    }
}
