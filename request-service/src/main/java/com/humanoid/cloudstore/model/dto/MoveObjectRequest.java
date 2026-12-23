package com.humanoid.cloudstore.model.dto;

/** New bucket and/or name for a file; a null field keeps the current value. */
public record MoveObjectRequest(String bucket, String name) {
}
