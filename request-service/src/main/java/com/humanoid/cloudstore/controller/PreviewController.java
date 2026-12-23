package com.humanoid.cloudstore.controller;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.client.CoordinatorObjectClient;
import com.humanoid.cloudstore.exception.ApiException;
import com.humanoid.cloudstore.model.AccessResult;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.model.Permission;
import com.humanoid.cloudstore.service.AccessService;
import com.humanoid.cloudstore.service.PreviewLinkService;
import com.humanoid.cloudstore.service.PreviewLinkService.PreviewLink;
import com.humanoid.cloudstore.util.CoordinatorUri;
import org.springframework.core.io.buffer.DataBuffer;
import org.springframework.http.HttpHeaders;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

/** What the caller may do (for permission-aware UI) and signed preview links (FR-U44, FR-U45). */
@RestController
@RequestMapping("/api/v1")
public class PreviewController {

	private final CoordinatorClient coordinator;
	private final CoordinatorObjectClient objects;
	private final AccessService access;
	private final PreviewLinkService links;

	public PreviewController(CoordinatorClient coordinator, CoordinatorObjectClient objects, AccessService access,
			PreviewLinkService links) {
		this.coordinator = coordinator;
		this.objects = objects;
		this.access = access;
		this.links = links;
	}

	/**
	 * The caller's permission on a bucket, a path in it (folder or file name) or an object, counting
	 * bucket, folder and file shares; {@code permission} is null when they have none (admins too).
	 */
	@GetMapping("/access")
	public Mono<AccessResult> myAccess(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam(required = false) String bucket, @RequestParam(required = false) String path,
			@RequestParam(name = "object_id", required = false) String objectId) {
		CoordinatorUri uri = CoordinatorUri.of("/coord/access").param("user_id", user.userId()).param("bucket", bucket)
				.param("path", path).param("object_id", objectId);
		return coordinator.get(uri, AccessResult.class);
	}

	/** A link that shows the file in the browser for {@link PreviewLinkService#LIFETIME}; needs READ. */
	@GetMapping("/objects/{objectId}/preview-link")
	public Mono<PreviewLink> previewLink(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId) {
		return access.requireObject(user, objectId, Permission.READ).thenReturn(links.create(objectId));
	}

	/** No Authorization header: the signature is the credential. Supports Range, so video can seek. */
	@GetMapping("/objects/{objectId}/content")
	public Mono<ResponseEntity<Flux<DataBuffer>>> content(@PathVariable String objectId, @RequestParam long expires,
			@RequestParam String signature, @RequestHeader(value = HttpHeaders.RANGE, required = false) String range) {
		if (!links.isValid(objectId, expires, signature)) {
			throw ApiException.forbidden("This preview link is invalid or has expired");
		}
		return objects.download(objectId, range, true);
	}
}
