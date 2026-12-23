package com.humanoid.cloudstore.service;

import com.humanoid.cloudstore.config.RequestServiceProperties;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.time.Duration;
import java.time.Instant;
import java.util.Base64;
import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import org.springframework.stereotype.Service;

/**
 * Signed, short-lived links for previews (FR-U44). An {@code <img>}, {@code <video>} or PDF frame
 * cannot send the Authorization header, so the link carries an HMAC of the object ID and expiry
 * instead. The key is the internal token, which never leaves the backend.
 */
@Service
public class PreviewLinkService {

	public static final Duration LIFETIME = Duration.ofMinutes(10);

	private final byte[] key;

	public PreviewLinkService(RequestServiceProperties properties) {
		this.key = ("preview-link:" + properties.internalToken()).getBytes(StandardCharsets.UTF_8);
	}

	public PreviewLink create(String objectId) {
		long expires = Instant.now().plus(LIFETIME).getEpochSecond();
		String url = "/api/v1/objects/" + objectId + "/content?expires=" + expires + "&signature=" + sign(objectId, expires);
		return new PreviewLink(url, Instant.ofEpochSecond(expires));
	}

	/** True if the signature matches and the link has not expired. */
	public boolean isValid(String objectId, long expires, String signature) {
		if (signature == null || Instant.now().getEpochSecond() > expires) {
			return false;
		}
		return MessageDigest.isEqual(sign(objectId, expires).getBytes(StandardCharsets.UTF_8),
				signature.getBytes(StandardCharsets.UTF_8));
	}

	private String sign(String objectId, long expires) {
		try {
			Mac mac = Mac.getInstance("HmacSHA256");
			mac.init(new SecretKeySpec(key, "HmacSHA256"));
			byte[] digest = mac.doFinal((objectId + ":" + expires).getBytes(StandardCharsets.UTF_8));
			return Base64.getUrlEncoder().withoutPadding().encodeToString(digest);
		} catch (GeneralSecurityException e) {
			throw new IllegalStateException("HmacSHA256 unavailable", e);
		}
	}

	/** Relative URL (served by the Request Service) and when it stops working. */
	public record PreviewLink(String url, Instant expiresAt) {
	}
}
