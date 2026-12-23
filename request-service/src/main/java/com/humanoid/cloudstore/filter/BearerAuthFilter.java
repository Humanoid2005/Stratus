package com.humanoid.cloudstore.filter;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.exception.CoordinatorException;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.service.SessionCookies;
import com.humanoid.cloudstore.util.CoordinatorUri;
import java.nio.charset.StandardCharsets;
import java.util.Map;
import org.springframework.core.annotation.Order;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.http.server.reactive.ServerHttpRequest;
import org.springframework.http.server.reactive.ServerHttpResponse;
import org.springframework.stereotype.Component;
import org.springframework.web.server.ServerWebExchange;
import org.springframework.web.server.WebFilter;
import org.springframework.web.server.WebFilterChain;
import reactor.core.publisher.Mono;

/**
 * Requires credentials on every /api/v1 route except sign-up, login and signed preview content
 * (FR-U08, FR-U44): either {@code Authorization: Bearer <API key or session token>} (scripts and
 * tools) or the HttpOnly session cookie set at login (the web UI). Cookie-authenticated requests
 * that change data must also carry {@code X-Requested-With: cloudstore}, which other sites cannot
 * send, so a forged cross-site form cannot act as the user (CSRF). The token is either a web login session or an API key the user created. It is checked
 * by the Coordinator on every request, with no caching, so revoked keys stop working immediately (FR-U06).
 */
@Component
@Order(0)
public class BearerAuthFilter implements WebFilter {

	private static final String BEARER = "Bearer ";

	private final CoordinatorClient coordinator;
	private final SessionCookies cookies;

	public BearerAuthFilter(CoordinatorClient coordinator, SessionCookies cookies) {
		this.coordinator = coordinator;
		this.cookies = cookies;
	}

	@Override
	public Mono<Void> filter(ServerWebExchange exchange, WebFilterChain chain) {
		ServerHttpRequest request = exchange.getRequest();
		if (!requiresAuth(request)) {
			return chain.filter(exchange);
		}
		String header = request.getHeaders().getFirst(HttpHeaders.AUTHORIZATION);
		String token = header != null && header.startsWith(BEARER) ? header.substring(BEARER.length()).trim() : null;
		if (token == null || token.isEmpty()) {
			token = cookies.read(request);
			if (token == null) {
				return reject(exchange.getResponse(), HttpStatus.UNAUTHORIZED, "unauthorized",
						"Not signed in: log in, or send Authorization: Bearer <API key>");
			}
			if (changesData(request) && !SessionCookies.CSRF_VALUE.equals(request.getHeaders().getFirst(SessionCookies.CSRF_HEADER))) {
				return reject(exchange.getResponse(), HttpStatus.FORBIDDEN, "forbidden",
						"Missing " + SessionCookies.CSRF_HEADER + " header on a cookie-authenticated request");
			}
		}
		return coordinator.post(CoordinatorUri.of("/coord/auth/verify"), Map.of("token", token), AuthUser.class)
				.onErrorResume(CoordinatorException.class, e -> e.getStatus().value() == 401
						? reject(exchange.getResponse(), HttpStatus.UNAUTHORIZED, "unauthorized",
								"Session expired or credentials revoked; please sign in again")
								.then(Mono.<AuthUser>empty())
						: Mono.error(e))
				.flatMap(user -> {
					exchange.getAttributes().put(AuthUser.ATTRIBUTE, user);
					return chain.filter(exchange);
				});
	}

	private static boolean requiresAuth(ServerHttpRequest request) {
		String path = request.getPath().value();
		if (!path.startsWith("/api/v1/") || request.getMethod() == HttpMethod.OPTIONS) {
			return false;
		}
		boolean publicRoute = request.getMethod() == HttpMethod.POST
				&& (path.equals("/api/v1/auth/signup") || path.equals("/api/v1/auth/login"));
		// Preview content carries its own signature instead (PreviewController).
		boolean signedPreview = request.getMethod() == HttpMethod.GET && path.startsWith("/api/v1/objects/")
				&& path.endsWith("/content");
		return !publicRoute && !signedPreview;
	}

	private static boolean changesData(ServerHttpRequest request) {
		HttpMethod method = request.getMethod();
		return method != HttpMethod.GET && method != HttpMethod.HEAD && method != HttpMethod.OPTIONS;
	}

	private static Mono<Void> reject(ServerHttpResponse response, HttpStatus status, String error, String message) {
		response.setStatusCode(status);
		response.getHeaders().setContentType(MediaType.APPLICATION_JSON);
		byte[] body = ("{\"error\":\"" + error + "\",\"message\":\"" + message + "\"}").getBytes(StandardCharsets.UTF_8);
		return response.writeWith(Mono.just(response.bufferFactory().wrap(body)));
	}
}
