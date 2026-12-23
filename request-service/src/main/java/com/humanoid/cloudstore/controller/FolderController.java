package com.humanoid.cloudstore.controller;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.client.CoordinatorObjectClient;
import com.humanoid.cloudstore.exception.ApiException;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.model.Permission;
import com.humanoid.cloudstore.model.dto.MoveFolderRequest;
import com.humanoid.cloudstore.model.dto.ShareRequest;
import com.humanoid.cloudstore.service.AccessService;
import com.humanoid.cloudstore.util.CoordinatorUri;
import org.springframework.core.io.buffer.DataBuffer;
import org.springframework.http.HttpMethod;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

/**
 * Folders: move/rename, delete, download as zip and sharing (FR-U36, FR-U38 to FR-U41). A folder is
 * a name prefix such as {@code docs/reports/}, passed as the {@code path} query param.
 */
@RestController
@RequestMapping("/api/v1/folders")
public class FolderController {

	private final CoordinatorClient coordinator;
	private final CoordinatorObjectClient objects;
	private final AccessService access;

	public FolderController(CoordinatorClient coordinator, CoordinatorObjectClient objects, AccessService access) {
		this.coordinator = coordinator;
		this.objects = objects;
		this.access = access;
	}

	/** Needs WRITE on the folder and WRITE where it is going. */
	@PostMapping("/move")
	public Mono<ResponseEntity<Object>> move(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestBody MoveFolderRequest body) {
		String bucket = required(body.bucket(), "bucket");
		String path = required(body.path(), "path");
		String targetPath = required(body.targetPath(), "target_path");
		String targetBucket = body.targetBucket() == null || body.targetBucket().isBlank() ? bucket : body.targetBucket();
		return access.requirePath(user, bucket, path, Permission.WRITE)
				.then(access.requirePath(user, targetBucket, targetPath, Permission.WRITE))
				.then(coordinator.forward(HttpMethod.POST, CoordinatorUri.of("/coord/folders/move"),
						new MoveFolderRequest(bucket, path, targetBucket, targetPath)));
	}

	/** Deletes the folder and everything in it. */
	@DeleteMapping
	public Mono<ResponseEntity<Object>> delete(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam String bucket, @RequestParam String path) {
		return access.requirePath(user, bucket, path, Permission.WRITE)
				.then(coordinator.forward(HttpMethod.DELETE, folderUri("/coord/folders", bucket, path)));
	}

	/** Streams the folder as a zip; the Coordinator builds it on the fly. */
	@GetMapping("/download")
	public Mono<ResponseEntity<Flux<DataBuffer>>> download(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam String bucket, @RequestParam String path) {
		return access.requirePath(user, bucket, path, Permission.READ).then(objects.downloadFolder(bucket, path));
	}

	/** Folders shared with the caller, with who shared each one. */
	@GetMapping("/shared")
	public Mono<ResponseEntity<Object>> shared(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user) {
		return coordinator.forward(HttpMethod.GET, CoordinatorUri.of("/coord/folders/shared").param("user_id", user.userId()));
	}

	/** Bucket owners and admins only; checked by the Coordinator. */
	@GetMapping("/permissions")
	public Mono<ResponseEntity<Object>> shares(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam String bucket, @RequestParam String path) {
		return coordinator.forward(HttpMethod.GET, acting(folderUri("/coord/folders/permissions", bucket, path), user));
	}

	@PostMapping("/permissions")
	public Mono<ResponseEntity<Object>> share(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam String bucket, @RequestParam String path, @RequestBody ShareRequest body) {
		required(body.user(), "user");
		Permission permission = Permission.parse(body.permission());
		if (permission == null || permission == Permission.OWNER) {
			throw ApiException.badRequest("folder permission must be READ or WRITE");
		}
		return coordinator.forward(HttpMethod.POST, acting(folderUri("/coord/folders/permissions", bucket, path), user), body);
	}

	@DeleteMapping("/permissions/{userId}")
	public Mono<ResponseEntity<Object>> unshare(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam String bucket, @RequestParam String path, @PathVariable String userId) {
		return coordinator.forward(HttpMethod.DELETE,
				acting(folderUri("/coord/folders/permissions/{}", bucket, path, userId), user));
	}

	private static CoordinatorUri folderUri(String template, String bucket, String path, Object... segments) {
		return CoordinatorUri.of(template, segments).param("bucket", bucket).param("path", path);
	}

	private static CoordinatorUri acting(CoordinatorUri uri, AuthUser user) {
		return uri.param("acting_user_id", user.userId()).param("acting_role", user.role());
	}

	private static String required(String value, String name) {
		if (value == null || value.isBlank()) {
			throw ApiException.badRequest(name + " is required");
		}
		return value;
	}
}
