package com.humanoid.cloudstore.util;

import com.humanoid.cloudstore.exception.ApiException;
import java.nio.charset.StandardCharsets;
import java.util.Map;
import java.util.regex.Pattern;

/** Input checks done before calling the Coordinator, so bad requests fail fast with 400. */
public final class RequestRules {

	private static final Pattern USERNAME = Pattern.compile("^[A-Za-z0-9_.-]{3,32}$");
	private static final Pattern BUCKET = Pattern.compile("^[a-z0-9-]{3,63}$");
	private static final Pattern EMAIL = Pattern.compile("^[^\\s@]+@[^\\s@]+\\.[^\\s@]+$");
	private static final Pattern PHONE = Pattern.compile("^\\+?[0-9]{7,15}$");
	private static final int MIN_PASSWORD_CHARS = 8;
	private static final int MAX_PASSWORD_BYTES = 72;

	private RequestRules() {
	}

	/** Username, password, email and mobile number are all required to create an account. */
	public static void requireSignUp(String username, String password, String email, String phone) {
		if (username == null || !USERNAME.matcher(username).matches()) {
			throw ApiException.badRequest("username must be 3-32 characters: letters, digits, '_', '.', '-'");
		}
		requirePassword(password, username, email);
		if (email == null || email.length() > 254 || !EMAIL.matcher(email.trim()).matches()) {
			throw ApiException.badRequest("a valid email address is required");
		}
		String digits = phone == null ? "" : phone.replaceAll("[\\s()-]", "");
		if (!PHONE.matcher(digits).matches()) {
			throw ApiException.badRequest("a valid mobile number is required (7-15 digits, optional +)");
		}
	}

	/**
	 * At least 8 characters; at most 72 bytes, because bcrypt only hashes the first 72 bytes; and not
	 * the account's own username or email (FR-U01).
	 */
	public static void requirePassword(String password, String... identifiers) {
		if (password == null || password.codePointCount(0, password.length()) < MIN_PASSWORD_CHARS) {
			throw ApiException.badRequest("password must be at least " + MIN_PASSWORD_CHARS + " characters");
		}
		if (password.getBytes(StandardCharsets.UTF_8).length > MAX_PASSWORD_BYTES) {
			throw ApiException.badRequest("password must be at most " + MAX_PASSWORD_BYTES + " bytes (about "
					+ MAX_PASSWORD_BYTES + " letters)");
		}
		for (String id : identifiers) {
			if (id != null && !id.isBlank() && id.trim().equalsIgnoreCase(password)) {
				throw ApiException.badRequest("password must not be your username or email");
			}
		}
	}

	public static void requireBucketName(String name) {
		if (name == null || !BUCKET.matcher(name).matches()) {
			throw ApiException.badRequest("bucket name must be 3-63 characters: a-z, 0-9, '-'");
		}
	}

	public static void requireLimit(Integer limit, int max) {
		if (limit != null && (limit < 1 || limit > max)) {
			throw ApiException.badRequest("limit must be between 1 and " + max);
		}
	}

	/** Custom metadata must be flat string-to-string pairs (FR-U29). */
	public static void requireFlatMetadata(Map<String, Object> metadata) {
		if (metadata == null) {
			throw ApiException.badRequest("metadata must be a JSON object");
		}
		metadata.forEach((key, value) -> {
			if (key == null || key.isBlank() || key.length() > 128) {
				throw ApiException.badRequest("metadata keys must be 1-128 characters");
			}
			if (!(value instanceof String text) || text.length() > 1024) {
				throw ApiException.badRequest("metadata value for '" + key + "' must be a string up to 1024 characters");
			}
		});
	}
}
