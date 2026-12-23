package com.humanoid.cloudstore.client;

import com.humanoid.cloudstore.config.RequestServiceProperties;
import com.humanoid.cloudstore.exception.CoordinatorException;
import com.humanoid.cloudstore.util.CoordinatorUri;
import java.net.URI;
import org.springframework.http.HttpMethod;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.ResponseEntity;
import org.springframework.stereotype.Component;
import org.springframework.web.reactive.function.client.ClientResponse;
import org.springframework.web.reactive.function.client.WebClient;
import reactor.core.publisher.Mono;

/**
 * JSON calls to the Coordinator's {@code /coord} API. Coordinator errors become
 * {@link CoordinatorException}s, which are relayed to the client unchanged.
 */
@Component
public class CoordinatorClient {

	private final WebClient webClient;
	private final String baseUrl;

	public CoordinatorClient(WebClient coordinatorWebClient, RequestServiceProperties properties) {
		this.webClient = coordinatorWebClient;
		this.baseUrl = properties.coordinatorUrl();
	}

	/** Reads a JSON response into {@code type}. */
	public <T> Mono<T> get(CoordinatorUri uri, Class<T> type) {
		return webClient.get().uri(absolute(uri)).retrieve()
				.onStatus(HttpStatusCode::isError, CoordinatorClient::toException)
				.bodyToMono(type);
	}

	/** Posts a JSON body and reads the JSON response into {@code type}. */
	public <T> Mono<T> post(CoordinatorUri uri, Object body, Class<T> type) {
		return webClient.post().uri(absolute(uri)).bodyValue(body).retrieve()
				.onStatus(HttpStatusCode::isError, CoordinatorClient::toException)
				.bodyToMono(type);
	}

	/**
	 * Calls the Coordinator and returns its status and JSON body unchanged, so the client sees
	 * the same 200/201/204 the Coordinator chose.
	 */
	public Mono<ResponseEntity<Object>> forward(HttpMethod method, CoordinatorUri uri, Object body) {
		WebClient.RequestBodySpec request = webClient.method(method).uri(absolute(uri));
		WebClient.RequestHeadersSpec<?> spec = body == null ? request : request.bodyValue(body);
		return spec.retrieve()
				.onStatus(HttpStatusCode::isError, CoordinatorClient::toException)
				.toEntity(Object.class)
				.map(entity -> ResponseEntity.status(entity.getStatusCode()).body(entity.getBody()));
	}

	public Mono<ResponseEntity<Object>> forward(HttpMethod method, CoordinatorUri uri) {
		return forward(method, uri, null);
	}

	URI absolute(CoordinatorUri uri) {
		return URI.create(baseUrl + uri);
	}

	static Mono<? extends Throwable> toException(ClientResponse response) {
		return response.bodyToMono(String.class)
				.defaultIfEmpty("")
				.map(body -> new CoordinatorException(response.statusCode(), body));
	}
}
