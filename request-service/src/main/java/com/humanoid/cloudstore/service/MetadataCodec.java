package com.humanoid.cloudstore.service;

import com.humanoid.cloudstore.exception.ApiException;
import com.humanoid.cloudstore.util.RequestRules;
import java.util.Base64;
import java.util.Map;
import org.springframework.stereotype.Service;
import tools.jackson.core.JacksonException;
import tools.jackson.core.type.TypeReference;
import tools.jackson.databind.json.JsonMapper;

/** Validates the upload's {@code metadata} field and encodes it for the Coordinator header. */
@Service
public class MetadataCodec {

	private static final TypeReference<Map<String, Object>> MAP = new TypeReference<>() {
	};

	private final JsonMapper jsonMapper;

	public MetadataCodec(JsonMapper jsonMapper) {
		this.jsonMapper = jsonMapper;
	}

	/**
	 * @param json the raw multipart field, may be null
	 * @return base64url JSON for the {@code X-Object-Metadata} header, or null when there is none
	 */
	public String toHeader(String json) {
		if (json == null || json.isBlank()) {
			return null;
		}
		Map<String, Object> metadata;
		try {
			metadata = jsonMapper.readValue(json, MAP);
		} catch (JacksonException e) {
			throw ApiException.badRequest("metadata must be a JSON object");
		}
		RequestRules.requireFlatMetadata(metadata);
		byte[] normalized = jsonMapper.writeValueAsBytes(metadata);
		return Base64.getUrlEncoder().withoutPadding().encodeToString(normalized);
	}
}
