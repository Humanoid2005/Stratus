package com.humanoid.cloudstore.model;

/** The bucket a request targets and the caller's permission on it (null when none). */
public record AccessResult(String bucket, String permission) {
}
