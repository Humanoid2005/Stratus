package com.humanoid.cloudstore.controller;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.exception.ApiException;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.model.Permission;
import com.humanoid.cloudstore.model.dto.PermissionRequest;
import com.humanoid.cloudstore.model.dto.QuotaRequest;
import com.humanoid.cloudstore.service.AccessService;
import com.humanoid.cloudstore.util.CoordinatorUri;
import com.humanoid.cloudstore.util.RequestRules;
import java.util.HashMap;
import java.util.Map;
import org.springframework.http.HttpMethod;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Mono;

/** Buckets, quotas and bucket permissions (FR-U09 to FR-U15, FR-A06). */
@RestController
@RequestMapping("/api/v1/buckets")
public class BucketController {

	private final CoordinatorClient coordinator;
	private final AccessService access;

	public BucketController(CoordinatorClient coordinator, AccessService access) {
		this.coordinator = coordinator;
		this.access = access;
	}

	@PutMapping("/{name}")
	public Mono<ResponseEntity<Object>> create(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String name) {
		RequestRules.requireBucketName(name);
		return coordinator.forward(HttpMethod.PUT, CoordinatorUri.of("/coord/buckets/{}", name)
				.param("owner_id", user.userId()));
	}

	@GetMapping
	public Mono<ResponseEntity<Object>> list(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user) {
		return coordinator.forward(HttpMethod.GET, CoordinatorUri.of("/coord/buckets")
				.param("user_id", user.userId()));
	}

	@GetMapping("/{name}")
	public Mono<ResponseEntity<Object>> details(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String name) {
		return access.requireBucket(user, name, Permission.READ).then(coordinator.forward(HttpMethod.GET,
				CoordinatorUri.of("/coord/buckets/{}", name).param("user_id", user.userId())));
	}

	@DeleteMapping("/{name}")
	public Mono<ResponseEntity<Object>> delete(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String name) {
		return access.requireBucket(user, name, Permission.OWNER)
				.then(coordinator.forward(HttpMethod.DELETE, CoordinatorUri.of("/coord/buckets/{}", name)));
	}

	/** Admin only: {@code {"quota_bytes": 1000000}} or {@code null} for unlimited. */
	@PatchMapping("/{name}")
	public Mono<ResponseEntity<Object>> setQuota(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String name, @RequestBody QuotaRequest body) {
		Map<String, Object> quota = new HashMap<>();
		quota.put("quota_bytes", body.quotaBytes());
		return access.requireAdmin(user).then(coordinator.forward(HttpMethod.PATCH,
				CoordinatorUri.of("/coord/buckets/{}", name).param("user_id", user.userId()), quota));
	}

	@PutMapping("/{name}/permissions/{userId}")
	public Mono<ResponseEntity<Object>> grant(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String name, @PathVariable String userId, @RequestBody PermissionRequest body) {
		if (Permission.parse(body.permission()) == null) {
			throw ApiException.badRequest("permission must be READ, WRITE or OWNER");
		}
		return access.requireBucket(user, name, Permission.OWNER).then(coordinator.forward(HttpMethod.PUT,
				CoordinatorUri.of("/coord/buckets/{}/permissions/{}", name, userId), body));
	}

	@DeleteMapping("/{name}/permissions/{userId}")
	public Mono<ResponseEntity<Object>> revoke(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String name, @PathVariable String userId) {
		return access.requireBucket(user, name, Permission.OWNER).then(coordinator.forward(HttpMethod.DELETE,
				CoordinatorUri.of("/coord/buckets/{}/permissions/{}", name, userId)));
	}
}
