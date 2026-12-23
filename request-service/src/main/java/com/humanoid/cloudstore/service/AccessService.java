package com.humanoid.cloudstore.service;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.exception.ApiException;
import com.humanoid.cloudstore.model.AccessResult;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.model.Permission;
import com.humanoid.cloudstore.util.CoordinatorUri;
import org.springframework.stereotype.Service;
import reactor.core.publisher.Mono;

/**
 * Checks permissions before any data work (AUTH step 5, FR-U15). The Coordinator combines
 * bucket, folder and file shares, and returns 404 if the bucket or object does not exist.
 */
@Service
public class AccessService {

	private final CoordinatorClient coordinator;

	public AccessService(CoordinatorClient coordinator) {
		this.coordinator = coordinator;
	}

	/** @param bucket the target bucket, or null for the user's personal bucket */
	public Mono<String> requireBucket(AuthUser user, String bucket, Permission required) {
		return check(user, CoordinatorUri.of("/coord/access").param("user_id", user.userId()).param("bucket", bucket),
				required);
	}

	/**
	 * Checks access to a path inside a bucket: an object name or a folder path such as {@code docs/}.
	 * Folder shares count, so someone with a shared folder can work inside it without bucket access.
	 *
	 * @param bucket the target bucket, or null for the user's personal bucket
	 * @param path the object name or folder path, or null for the bucket itself
	 */
	public Mono<String> requirePath(AuthUser user, String bucket, String path, Permission required) {
		return check(user, CoordinatorUri.of("/coord/access").param("user_id", user.userId()).param("bucket", bucket)
				.param("path", path == null || path.isEmpty() ? null : path), required);
	}

	/** Checks access to the object (bucket, containing folders and the file itself). */
	public Mono<String> requireObject(AuthUser user, String objectId, Permission required) {
		return check(user, CoordinatorUri.of("/coord/access").param("user_id", user.userId())
				.param("object_id", objectId), required);
	}

	public Mono<Void> requireAdmin(AuthUser user) {
		return user.hasAdminRole() ? Mono.empty() : Mono.error(ApiException.forbidden("Admin access required"));
	}

	private Mono<String> check(AuthUser user, CoordinatorUri uri, Permission required) {
		return coordinator.get(uri, AccessResult.class).flatMap(access -> {
			Permission granted = Permission.parse(access.permission());
			// Admins get no exception: user data is visible only to people it was shared with (FR-A02).
			if (granted != null && granted.allows(required)) {
				return Mono.just(access.bucket());
			}
			return Mono.error(ApiException.forbidden(required + " permission required in bucket " + access.bucket()));
		});
	}
}
