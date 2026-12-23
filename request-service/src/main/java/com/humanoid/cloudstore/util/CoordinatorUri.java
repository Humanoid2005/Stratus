package com.humanoid.cloudstore.util;

import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.util.StringJoiner;
import org.springframework.web.util.UriUtils;

/**
 * Builds Coordinator paths with every path segment and query value percent-encoded, so values
 * such as a prefix containing {@code +} or {@code &} reach the Coordinator unchanged.
 */
public final class CoordinatorUri {

	private final StringBuilder path = new StringBuilder();
	private final StringJoiner query = new StringJoiner("&");

	private CoordinatorUri() {
	}

	/** @param template a path where each {@code {}} is replaced by the next encoded segment */
	public static CoordinatorUri of(String template, Object... segments) {
		CoordinatorUri uri = new CoordinatorUri();
		String[] parts = template.split("\\{}", -1);
		for (int i = 0; i < parts.length; i++) {
			uri.path.append(parts[i]);
			if (i < segments.length) {
				uri.path.append(UriUtils.encodePathSegment(String.valueOf(segments[i]), StandardCharsets.UTF_8));
			}
		}
		return uri;
	}

	/** Adds a query parameter; null or empty values are skipped. */
	public CoordinatorUri param(String name, Object value) {
		if (value != null && !value.toString().isEmpty()) {
			query.add(name + "=" + URLEncoder.encode(value.toString(), StandardCharsets.UTF_8).replace("+", "%20"));
		}
		return this;
	}

	@Override
	public String toString() {
		return query.length() == 0 ? path.toString() : path + "?" + query;
	}
}
