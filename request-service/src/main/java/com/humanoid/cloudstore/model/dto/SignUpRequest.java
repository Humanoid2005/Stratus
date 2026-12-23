package com.humanoid.cloudstore.model.dto;

/** Account creation: all four fields are required (FR-U01). */
public record SignUpRequest(String username, String password, String email, String phone) {
}
