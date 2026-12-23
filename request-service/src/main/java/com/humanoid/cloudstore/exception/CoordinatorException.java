package com.humanoid.cloudstore.exception;

import org.springframework.http.HttpStatusCode;

/** An error response from the Coordinator; its status and JSON body are relayed to the client as-is. */
public class CoordinatorException extends RuntimeException {

	private final HttpStatusCode status;
	private final String body;

	public CoordinatorException(HttpStatusCode status, String body) {
		super("Coordinator returned " + status + ": " + body);
		this.status = status;
		this.body = body;
	}

	public HttpStatusCode getStatus() {
		return status;
	}

	public String getBody() {
		return body;
	}
}
