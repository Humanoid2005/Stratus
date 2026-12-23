package com.humanoid.cloudstore.controller;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.service.AccessService;
import com.humanoid.cloudstore.util.CoordinatorUri;
import com.humanoid.cloudstore.util.RequestRules;
import org.springframework.http.HttpMethod;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Mono;

/** Admin-only routes: users, keys, system status and chunk locations (FR-A03 to FR-A08). */
@RestController
@RequestMapping("/api/v1")
public class AdminController {

	private final CoordinatorClient coordinator;
	private final AccessService access;

	public AdminController(CoordinatorClient coordinator, AccessService access) {
		this.coordinator = coordinator;
		this.access = access;
	}

	@GetMapping("/users")
	public Mono<ResponseEntity<Object>> listUsers(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam(required = false) Integer limit, @RequestParam(required = false) Integer offset) {
		RequestRules.requireLimit(limit, 1000);
		CoordinatorUri uri = CoordinatorUri.of("/coord/users").param("limit", limit).param("offset", offset);
		return access.requireAdmin(user).then(coordinator.forward(HttpMethod.GET, uri));
	}

	@DeleteMapping("/users/{userId}")
	public Mono<ResponseEntity<Object>> deleteUser(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String userId) {
		CoordinatorUri uri = CoordinatorUri.of("/coord/users/{}", userId).param("acting_user_id", user.userId());
		return access.requireAdmin(user).then(coordinator.forward(HttpMethod.DELETE, uri));
	}

	@DeleteMapping("/users/{userId}/keys/{keyId}")
	public Mono<ResponseEntity<Object>> revokeKey(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String userId, @PathVariable String keyId) {
		CoordinatorUri uri = CoordinatorUri.of("/coord/users/{}/keys/{}", userId, keyId);
		return access.requireAdmin(user).then(coordinator.forward(HttpMethod.DELETE, uri));
	}

	@GetMapping("/admin/status")
	public Mono<ResponseEntity<Object>> status(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user) {
		return access.requireAdmin(user)
				.then(coordinator.forward(HttpMethod.GET, CoordinatorUri.of("/coord/admin/status")));
	}

	/** Where chunk copies live, problem chunks first; objects only as a short ID, never names (FR-A08). */
	@GetMapping("/admin/chunk-map")
	public Mono<ResponseEntity<Object>> chunkMap(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam(required = false) Integer limit) {
		RequestRules.requireLimit(limit, 1000);
		CoordinatorUri uri = CoordinatorUri.of("/coord/admin/chunk-map").param("limit", limit);
		return access.requireAdmin(user).then(coordinator.forward(HttpMethod.GET, uri));
	}

	/** Every bucket's owner, size, file count and quota, for quota management; no contents (FR-A06). */
	@GetMapping("/admin/buckets")
	public Mono<ResponseEntity<Object>> buckets(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user) {
		return access.requireAdmin(user)
				.then(coordinator.forward(HttpMethod.GET, CoordinatorUri.of("/coord/admin/buckets")));
	}
}
