package com.humanoid.cloudstore.model.dto;

/** Share with the user who has this username or email. */
public record ShareRequest(String user, String permission) {
}
