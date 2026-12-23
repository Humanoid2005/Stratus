package com.humanoid.cloudstore.service;

import com.github.benmanes.caffeine.cache.Cache;
import com.github.benmanes.caffeine.cache.Caffeine;
import com.humanoid.cloudstore.config.RequestServiceProperties;
import com.humanoid.cloudstore.exception.ApiException;
import io.github.bucket4j.Bucket;
import java.net.InetSocketAddress;
import java.time.Duration;
import org.springframework.http.server.reactive.ServerHttpRequest;
import org.springframework.stereotype.Service;

/**
 * Token-bucket limits on sign-up and password-based key requests, per client IP and per
 * username, to slow down password guessing and mass sign-ups (FR-S03).
 */
@Service
public class RateLimitService {

	private final Cache<String, Bucket> buckets = Caffeine.newBuilder()
			.expireAfterAccess(Duration.ofMinutes(10))
			.maximumSize(100_000)
			.build();
	private final int perMinute;

	public RateLimitService(RequestServiceProperties properties) {
		this.perMinute = properties.rateLimit().requestsPerMinute();
	}

	/** Throws 429 if either the caller's IP or the username is over the limit. */
	public void check(ServerHttpRequest request, String username) {
		boolean allowed = consume("ip:" + clientIp(request));
		if (username != null && !username.isBlank()) {
			allowed &= consume("user:" + username.toLowerCase());
		}
		if (!allowed) {
			throw ApiException.tooManyRequests("Too many attempts, try again in a minute");
		}
	}

	private boolean consume(String key) {
		return buckets.get(key, k -> Bucket.builder()
				.addLimit(limit -> limit.capacity(perMinute).refillGreedy(perMinute, Duration.ofMinutes(1)))
				.build())
				.tryConsume(1);
	}

	/** Uses the first X-Forwarded-For entry when behind a proxy (the UI's nginx). */
	private static String clientIp(ServerHttpRequest request) {
		String forwarded = request.getHeaders().getFirst("X-Forwarded-For");
		if (forwarded != null && !forwarded.isBlank()) {
			return forwarded.split(",")[0].trim();
		}
		InetSocketAddress remote = request.getRemoteAddress();
		return remote == null ? "unknown" : remote.getAddress().getHostAddress();
	}
}
