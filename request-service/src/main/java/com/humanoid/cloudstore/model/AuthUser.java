package com.humanoid.cloudstore.model;

/** Identity behind a valid session token or API key, as returned by the Coordinator. */
public record AuthUser(String userId, String username, String email, String role) {

	/** Request attribute under which the authenticated user is stored. */
	public static final String ATTRIBUTE = "authUser";

	/** Not named isAdmin() so JSON serialisation does not add an extra "admin" field. */
	public boolean hasAdminRole() {
		return "ADMIN".equals(role);
	}
}
