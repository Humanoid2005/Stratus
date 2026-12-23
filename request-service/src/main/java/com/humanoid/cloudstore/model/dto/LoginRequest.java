package com.humanoid.cloudstore.model.dto;

/** {@code login} is a username or an email address. */
public record LoginRequest(String login, String password) {
}
