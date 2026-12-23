package com.humanoid.cloudstore.client;

import com.humanoid.cloudstore.util.CoordinatorUri;
import java.util.List;
import org.springframework.core.io.buffer.DataBuffer;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.stereotype.Component;
import org.springframework.web.reactive.function.BodyInserters;
import org.springframework.web.reactive.function.client.WebClient;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

/** Streams object bytes to and from the Coordinator without buffering whole objects (FR-S07). */
@Component
public class CoordinatorObjectClient {

	private static final List<String> DOWNLOAD_HEADERS = List.of(HttpHeaders.CONTENT_TYPE,
			HttpHeaders.CONTENT_LENGTH, HttpHeaders.CONTENT_DISPOSITION, HttpHeaders.ETAG,
			HttpHeaders.CONTENT_RANGE, HttpHeaders.ACCEPT_RANGES);

	private final WebClient webClient;
	private final CoordinatorClient coordinator;

	public CoordinatorObjectClient(WebClient coordinatorWebClient, CoordinatorClient coordinator) {
		this.webClient = coordinatorWebClient;
		this.coordinator = coordinator;
	}

	/** Pipes the upload body to the Coordinator; details travel as query params and a header. */
	public Mono<ResponseEntity<Object>> upload(UploadRequest request, Flux<DataBuffer> content) {
		CoordinatorUri uri = CoordinatorUri.of("/coord/objects")
				.param("bucket", request.bucket())
				.param("name", request.name())
				.param("content_type", request.contentType())
				.param("uploaded_by", request.uploadedBy())
				.param("replace", request.replace() ? "true" : null);
		return webClient.post().uri(coordinator.absolute(uri))
				.contentType(MediaType.APPLICATION_OCTET_STREAM)
				.headers(headers -> {
					if (request.metadataHeader() != null) {
						headers.set("X-Object-Metadata", request.metadataHeader());
					}
				})
				.body(BodyInserters.fromDataBuffers(content))
				.retrieve()
				.onStatus(HttpStatusCode::isError, CoordinatorClient::toException)
				.toEntity(Object.class)
				.map(entity -> ResponseEntity.status(entity.getStatusCode()).body(entity.getBody()));
	}

	/** Streams the object back, passing through the download headers and any Range request. */
	public Mono<ResponseEntity<Flux<DataBuffer>>> download(String objectId, String rangeHeader) {
		return download(objectId, rangeHeader, false);
	}

	/** @param inline true to have the browser display the file (previews) instead of saving it */
	public Mono<ResponseEntity<Flux<DataBuffer>>> download(String objectId, String rangeHeader, boolean inline) {
		return stream(CoordinatorUri.of("/coord/objects/{}/data", objectId).param("inline", inline ? "true" : null),
				rangeHeader);
	}

	/** Streams a folder as a zip file (FR-U41). */
	public Mono<ResponseEntity<Flux<DataBuffer>>> downloadFolder(String bucket, String path) {
		return stream(CoordinatorUri.of("/coord/folders/archive").param("bucket", bucket).param("path", path), null);
	}

	private Mono<ResponseEntity<Flux<DataBuffer>>> stream(CoordinatorUri uri, String rangeHeader) {
		return webClient.get().uri(coordinator.absolute(uri))
				.headers(headers -> {
					if (rangeHeader != null) {
						headers.set(HttpHeaders.RANGE, rangeHeader);
					}
				})
				.retrieve()
				.onStatus(HttpStatusCode::isError, CoordinatorClient::toException)
				.toEntityFlux(DataBuffer.class)
				.map(entity -> {
					HttpHeaders headers = new HttpHeaders();
					DOWNLOAD_HEADERS.forEach(name -> {
						String value = entity.getHeaders().getFirst(name);
						if (value != null) {
							headers.set(name, value);
						}
					});
					return ResponseEntity.status(entity.getStatusCode()).headers(headers).body(entity.getBody());
				});
	}

	/** Everything the Coordinator needs alongside the upload stream. */
	public record UploadRequest(String bucket, String name, String contentType, String uploadedBy,
			String metadataHeader, boolean replace) {
	}
}
