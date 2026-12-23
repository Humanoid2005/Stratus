package com.humanoid.cloudstore.model.dto;

/** {@code quota_bytes: null} means unlimited. */
public record QuotaRequest(Long quotaBytes) {
}
