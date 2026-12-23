package com.humanoid.cloudstore.model.dto;

/** The signed-in user's password, re-checked before an API key is issued. */
public record CreateKeyRequest(String password) {
}
