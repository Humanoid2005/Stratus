package com.humanoid.cloudstore.service;

import com.humanoid.cloudstore.config.RequestServiceProperties;
import java.time.Duration;
import java.time.Instant;
import org.springframework.http.HttpCookie;
import org.springframework.http.ResponseCookie;
import org.springframework.http.server.reactive.ServerHttpRequest;
import org.springframework.stereotype.Service;

/**
 * The web login session lives in an HttpOnly cookie, so page scripts (including injected ones) can
 * never read the token (FR-U01a). SameSite=Strict keeps other sites from sending it; the CSRF header
 * check in BearerAuthFilter covers older browsers.
 */
@Service
public class SessionCookies {

	public static final String NAME = "mdcs_session";
	/** Header the UI sends on every request; other sites cannot add custom headers to cross-site requests. */
	public static final String CSRF_HEADER = "X-Requested-With";
	public static final String CSRF_VALUE = "cloudstore";

	private final boolean alwaysSecure;

	public SessionCookies(RequestServiceProperties properties) {
		this.alwaysSecure = properties.secureCookies();
	}

	public ResponseCookie create(String token, Instant expiresAt, ServerHttpRequest request) {
		Duration lifetime = Duration.between(Instant.now(), expiresAt);
		return base(token, request).maxAge(lifetime.isNegative() ? Duration.ZERO : lifetime).build();
	}

	/** Tells the browser to drop the cookie. */
	public ResponseCookie clear(ServerHttpRequest request) {
		return base("", request).maxAge(Duration.ZERO).build();
	}

	/** The session token from the cookie, or null. */
	public String read(ServerHttpRequest request) {
		HttpCookie cookie = request.getCookies().getFirst(NAME);
		return cookie == null || cookie.getValue().isBlank() ? null : cookie.getValue();
	}

	private ResponseCookie.ResponseCookieBuilder base(String value, ServerHttpRequest request) {
		return ResponseCookie.from(NAME, value).httpOnly(true).sameSite("Strict").path("/api")
				.secure(alwaysSecure || isHttps(request));
	}

	/** HTTPS directly or behind a proxy that says so (Secure cookies are not sent over plain HTTP). */
	private static boolean isHttps(ServerHttpRequest request) {
		return "https".equalsIgnoreCase(request.getURI().getScheme())
				|| "https".equalsIgnoreCase(request.getHeaders().getFirst("X-Forwarded-Proto"));
	}
}
