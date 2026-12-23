package com.humanoid.cloudstore.controller;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.model.dto.CreateKeyRequest;
import com.humanoid.cloudstore.model.dto.LoginRequest;
import com.humanoid.cloudstore.model.dto.SignUpRequest;
import com.humanoid.cloudstore.service.RateLimitService;
import com.humanoid.cloudstore.service.SessionCookies;
import com.humanoid.cloudstore.util.CoordinatorUri;
import com.humanoid.cloudstore.util.RequestRules;
import java.time.Instant;
import java.util.Map;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.http.server.reactive.ServerHttpRequest;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Mono;

/**
 * Accounts and credentials: sign-up and login (web sessions), and API keys that users create
 * themselves for programmatic access (FR-U01 to FR-U07).
 */
@RestController
@RequestMapping("/api/v1/auth")
public class AuthController {

	private final CoordinatorClient coordinator;
	private final RateLimitService rateLimits;
	private final SessionCookies cookies;

	public AuthController(CoordinatorClient coordinator, RateLimitService rateLimits, SessionCookies cookies) {
		this.coordinator = coordinator;
		this.rateLimits = rateLimits;
		this.cookies = cookies;
	}

	/** The Coordinator's answer to a login; only the expiry and user are passed on to the browser. */
	private record SessionCreated(String token, Instant expiresAt, Map<String, Object> user) {
	}

	@PostMapping("/signup")
	public Mono<ResponseEntity<Object>> signUp(@RequestBody SignUpRequest body, ServerHttpRequest request) {
		rateLimits.check(request, body.username());
		RequestRules.requireSignUp(body.username(), body.password(), body.email(), body.phone());
		return coordinator.forward(HttpMethod.POST, CoordinatorUri.of("/coord/users"), body);
	}

	/**
	 * Starts a web session. The token goes only into an HttpOnly cookie, never the response body,
	 * so scripts on the page cannot read it. Scripts and tools use API keys instead.
	 */
	@PostMapping("/login")
	public Mono<ResponseEntity<Map<String, Object>>> login(@RequestBody LoginRequest body, ServerHttpRequest request) {
		rateLimits.check(request, body.login());
		return coordinator.post(CoordinatorUri.of("/coord/sessions"), body, SessionCreated.class)
				.map(session -> ResponseEntity.status(HttpStatus.CREATED)
						.header(HttpHeaders.SET_COOKIE, cookies.create(session.token(), session.expiresAt(), request).toString())
						.body(Map.of("expires_at", session.expiresAt().toString(), "user", session.user())));
	}

	/** Ends the session (cookie or Bearer token) and clears the cookie. */
	@PostMapping("/logout")
	public Mono<ResponseEntity<Void>> logout(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user, ServerHttpRequest request) {
		String token = cookies.read(request);
		String header = request.getHeaders().getFirst(HttpHeaders.AUTHORIZATION);
		if (token == null && header != null && header.startsWith("Bearer ")) {
			token = header.substring("Bearer ".length()).trim();
		}
		ResponseEntity<Void> cleared = ResponseEntity.noContent()
				.header(HttpHeaders.SET_COOKIE, cookies.clear(request).toString()).build();
		return token == null ? Mono.just(cleared)
				: coordinator.forward(HttpMethod.DELETE, CoordinatorUri.of("/coord/sessions"), Map.of("token", token))
						.thenReturn(cleared);
	}

	/** The identity behind the caller's session or key; the UI uses it to show admin views. */
	@GetMapping("/me")
	public AuthUser me(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user) {
		return user;
	}

	/** Creates an API key for the signed-in user after re-checking the password; shown once. */
	@PostMapping("/keys")
	public Mono<ResponseEntity<Object>> createKey(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestBody CreateKeyRequest body, ServerHttpRequest request) {
		rateLimits.check(request, user.username());
		return coordinator.forward(HttpMethod.POST, CoordinatorUri.of("/coord/users/{}/keys", user.userId()), body);
	}

	@GetMapping("/keys")
	public Mono<ResponseEntity<Object>> listKeys(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user) {
		return coordinator.forward(HttpMethod.GET, CoordinatorUri.of("/coord/users/{}/keys", user.userId()));
	}

	@DeleteMapping("/keys/{keyId}")
	public Mono<ResponseEntity<Object>> revokeKey(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String keyId) {
		return coordinator.forward(HttpMethod.DELETE, CoordinatorUri.of("/coord/users/{}/keys/{}", user.userId(), keyId));
	}
}
