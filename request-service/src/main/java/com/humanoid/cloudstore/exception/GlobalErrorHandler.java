package com.humanoid.cloudstore.exception;

import java.util.Map;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.HttpStatus;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.reactive.function.client.WebClientRequestException;
import org.springframework.web.server.ResponseStatusException;
import org.springframework.web.server.ServerWebInputException;

/** Turns every failure into a {@code {"error": code, "message": text}} JSON body (FR-U30). */
@RestControllerAdvice
public class GlobalErrorHandler {

	private static final Logger log = LoggerFactory.getLogger(GlobalErrorHandler.class);

	@ExceptionHandler(ApiException.class)
	public ResponseEntity<Map<String, String>> handleApi(ApiException e) {
		return body(e.getStatus(), e.getCode(), e.getMessage());
	}

	/** The Coordinator already sends a JSON error body; relay it unchanged. */
	@ExceptionHandler(CoordinatorException.class)
	public ResponseEntity<String> handleCoordinator(CoordinatorException e) {
		String json = e.getBody() == null || e.getBody().isBlank()
				? "{\"error\":\"upstream_error\",\"message\":\"Coordinator error\"}"
				: e.getBody();
		return ResponseEntity.status(e.getStatus()).contentType(MediaType.APPLICATION_JSON).body(json);
	}

	@ExceptionHandler(WebClientRequestException.class)
	public ResponseEntity<Map<String, String>> handleUnreachable(WebClientRequestException e) {
		log.warn("Coordinator unreachable: {}", e.getMessage());
		return body(HttpStatus.SERVICE_UNAVAILABLE, "unavailable", "Storage service unavailable");
	}

	@ExceptionHandler(ServerWebInputException.class)
	public ResponseEntity<Map<String, String>> handleBadInput(ServerWebInputException e) {
		return body(HttpStatus.BAD_REQUEST, "invalid_request", e.getReason() == null ? "Invalid request" : e.getReason());
	}

	/** Unknown routes (e.g. an empty object ID) and wrong HTTP methods, instead of a 500. */
	@ExceptionHandler(ResponseStatusException.class)
	public ResponseEntity<Map<String, String>> handleStatus(ResponseStatusException e) {
		HttpStatus status = HttpStatus.resolve(e.getStatusCode().value());
		return body(status == null ? HttpStatus.BAD_REQUEST : status, "invalid_request",
				e.getReason() == null ? "Invalid request" : e.getReason());
	}

	@ExceptionHandler(Exception.class)
	public ResponseEntity<Map<String, String>> handleOther(Exception e) {
		log.error("Unhandled error", e);
		return body(HttpStatus.INTERNAL_SERVER_ERROR, "internal_error", "Internal server error");
	}

	private ResponseEntity<Map<String, String>> body(HttpStatusCode status, String code, String message) {
		return ResponseEntity.status(status).body(Map.of("error", code, "message", message));
	}
}
