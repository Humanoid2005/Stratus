package com.humanoid.cloudstore.controller;

import com.humanoid.cloudstore.client.CoordinatorClient;
import com.humanoid.cloudstore.client.CoordinatorObjectClient;
import com.humanoid.cloudstore.client.CoordinatorObjectClient.UploadRequest;
import com.humanoid.cloudstore.model.AuthUser;
import com.humanoid.cloudstore.exception.ApiException;
import com.humanoid.cloudstore.model.Permission;
import com.humanoid.cloudstore.model.dto.MoveObjectRequest;
import com.humanoid.cloudstore.service.AccessService;
import com.humanoid.cloudstore.service.MetadataCodec;
import com.humanoid.cloudstore.util.CoordinatorUri;
import com.humanoid.cloudstore.util.RequestRules;
import java.util.Map;
import org.springframework.core.io.buffer.DataBuffer;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.http.codec.multipart.FilePart;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestPart;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

/** Object upload, download, delete, listing, metadata and move (FR-U16 to FR-U29, FR-U37). */
@RestController
@RequestMapping("/api/v1/objects")
public class ObjectController {

	private final CoordinatorClient coordinator;
	private final CoordinatorObjectClient objects;
	private final AccessService access;
	private final MetadataCodec metadataCodec;

	public ObjectController(CoordinatorClient coordinator, CoordinatorObjectClient objects, AccessService access,
			MetadataCodec metadataCodec) {
		this.coordinator = coordinator;
		this.objects = objects;
		this.access = access;
		this.metadataCodec = metadataCodec;
	}

	/**
	 * Multipart upload: {@code file} (required), {@code metadata} JSON, {@code bucket} and
	 * {@code replace=true} to overwrite a file with the same name (optional; otherwise 409).
	 */
	@PostMapping(consumes = MediaType.MULTIPART_FORM_DATA_VALUE)
	public Mono<ResponseEntity<Object>> upload(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestPart("file") FilePart file,
			@RequestPart(value = "metadata", required = false) String metadata,
			@RequestPart(value = "bucket", required = false) String bucket,
			@RequestPart(value = "replace", required = false) String replace) {
		String metadataHeader = metadataCodec.toHeader(metadata);
		MediaType type = file.headers().getContentType();
		return access.requirePath(user, bucket, file.filename(), Permission.WRITE)
				.flatMap(target -> objects.upload(new UploadRequest(target, file.filename(),
						type == null ? null : type.toString(), user.userId(), metadataHeader, "true".equals(replace)),
						file.content()));
	}

	@GetMapping
	public Mono<ResponseEntity<Object>> list(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@RequestParam(required = false) String bucket, @RequestParam(required = false) String prefix,
			@RequestParam(required = false) String cursor, @RequestParam(required = false) Integer limit,
			@RequestParam(required = false) Boolean shared) {
		RequestRules.requireLimit(limit, 1000);
		CoordinatorUri uri = CoordinatorUri.of("/coord/objects").param("user_id", user.userId())
				.param("bucket", bucket).param("prefix", prefix)
				.param("cursor", cursor).param("limit", limit).param("shared", Boolean.TRUE.equals(shared) ? "true" : null);
		Mono<String> check = bucket == null || bucket.isBlank() ? Mono.just("")
				: access.requirePath(user, bucket, prefix, Permission.READ);
		return check.then(coordinator.forward(HttpMethod.GET, uri));
	}

	@GetMapping("/{objectId}")
	public Mono<ResponseEntity<Flux<DataBuffer>>> download(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId, @RequestHeader(value = HttpHeaders.RANGE, required = false) String range) {
		return access.requireObject(user, objectId, Permission.READ).then(objects.download(objectId, range));
	}

	@DeleteMapping("/{objectId}")
	public Mono<ResponseEntity<Object>> delete(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId) {
		return access.requireObject(user, objectId, Permission.WRITE)
				.then(coordinator.forward(HttpMethod.DELETE, CoordinatorUri.of("/coord/objects/{}", objectId)));
	}

	@GetMapping("/{objectId}/metadata")
	public Mono<ResponseEntity<Object>> metadata(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId) {
		return access.requireObject(user, objectId, Permission.READ).then(coordinator.forward(HttpMethod.GET,
				CoordinatorUri.of("/coord/objects/{}/metadata", objectId)));
	}

	/**
	 * Renames a file and/or moves it to another bucket (FR-U37). Needs WRITE on the file and, when the
	 * bucket changes, WRITE at the new location.
	 */
	@PostMapping("/{objectId}/move")
	public Mono<ResponseEntity<Object>> move(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId, @RequestBody MoveObjectRequest body) {
		if ((body.bucket() == null || body.bucket().isBlank()) && (body.name() == null || body.name().isBlank())) {
			throw ApiException.badRequest("give a new name, a new bucket or both");
		}
		return access.requireObject(user, objectId, Permission.WRITE)
				.flatMap(current -> body.bucket() == null || body.bucket().isBlank() || body.bucket().equals(current)
						? Mono.just(current) : access.requirePath(user, body.bucket(), body.name(), Permission.WRITE))
				.then(coordinator.forward(HttpMethod.POST, CoordinatorUri.of("/coord/objects/{}/move", objectId), body));
	}

	/** Adds or updates custom metadata without re-uploading the object (FR-U28). */
	@PatchMapping("/{objectId}/metadata")
	public Mono<ResponseEntity<Object>> patchMetadata(@RequestAttribute(AuthUser.ATTRIBUTE) AuthUser user,
			@PathVariable String objectId, @RequestBody Map<String, Object> body) {
		RequestRules.requireFlatMetadata(body);
		return access.requireObject(user, objectId, Permission.WRITE).then(coordinator.forward(HttpMethod.PATCH,
				CoordinatorUri.of("/coord/objects/{}/metadata", objectId), body));
	}
}
