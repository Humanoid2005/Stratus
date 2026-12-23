package com.humanoid.cloudstore.controller;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.exception.ApiException;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.model.Permission;
import com.humanoid.cloudstore.model.dto.ShareRequest;
import com.humanoid.cloudstore.service.AccessService;
import com.humanoid.cloudstore.util.CoordinatorUri;
import org.springframework.http.HttpMethod;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Mono;

/**
 * Sharing by username or email: whole buckets (bucket OWNER only) and single files (the uploader,
 * a bucket owner or an admin; checked by the Coordinator) (FR-U14, FR-U31 to FR-U33).
 */
@RestController
@RequestMapping("/api/v1")
public class SharingController {

	private final CoordinatorClient coordinator;
	private final AccessService access;

	public SharingController(CoordinatorClient coordinator, AccessService access) {
		this.coordinator = coordinator;
		this.access = access;
	}

	@GetMapping("/buckets/{name}/permissions")
	public Mono<ResponseEntity<Object>> bucketShares(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String name) {
		return access.requireBucket(user, name, Permission.OWNER)
				.then(coordinator.forward(HttpMethod.GET, CoordinatorUri.of("/coord/buckets/{}/permissions", name)));
	}

	@PostMapping("/buckets/{name}/permissions")
	public Mono<ResponseEntity<Object>> shareBucket(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String name, @RequestBody ShareRequest body) {
		requireShare(body, true);
		return access.requireBucket(user, name, Permission.OWNER)
				.then(coordinator.forward(HttpMethod.POST, CoordinatorUri.of("/coord/buckets/{}/permissions", name), body));
	}

	@GetMapping("/objects/{objectId}/permissions")
	public Mono<ResponseEntity<Object>> fileShares(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId) {
		return coordinator.forward(HttpMethod.GET, acting(CoordinatorUri.of("/coord/objects/{}/permissions", objectId), user));
	}

	@PostMapping("/objects/{objectId}/permissions")
	public Mono<ResponseEntity<Object>> shareFile(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId, @RequestBody ShareRequest body) {
		requireShare(body, false);
		return coordinator.forward(HttpMethod.POST,
				acting(CoordinatorUri.of("/coord/objects/{}/permissions", objectId), user), body);
	}

	@DeleteMapping("/objects/{objectId}/permissions/{userId}")
	public Mono<ResponseEntity<Object>> unshareFile(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId, @PathVariable String userId) {
		return coordinator.forward(HttpMethod.DELETE,
				acting(CoordinatorUri.of("/coord/objects/{}/permissions/{}", objectId, userId), user));
	}

	private static CoordinatorUri acting(CoordinatorUri uri, AuthUser user) {
		return uri.param("acting_user_id", user.userId()).param("acting_role", user.role());
	}

	/** Files can be shared as READ or WRITE; buckets also as OWNER. */
	private static void requireShare(ShareRequest body, boolean ownerAllowed) {
		if (body.user() == null || body.user().isBlank()) {
			throw ApiException.badRequest("enter a username or email to share with");
		}
		Permission permission = Permission.parse(body.permission());
		if (permission == null || (!ownerAllowed && permission == Permission.OWNER)) {
			throw ApiException.badRequest(ownerAllowed ? "permission must be READ, WRITE or OWNER"
					: "file permission must be READ or WRITE");
		}
	}
}
