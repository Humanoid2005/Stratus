package com.humanoid.cloudstore.config;

import org.springframework.boot.context.properties.ConfigurationProperties;

/** Request Service settings, bound from the {@code request-service.*} properties. */
@ConfigurationProperties("request-service")
public record RequestServiceProperties(String coordinatorUrl, String internalToken, RateLimit rateLimit,
		boolean secureCookies) {

	/** Limit for sign-up and password-based key requests (FR-S03). */
	public record RateLimit(int requestsPerMinute) {
	}
}
