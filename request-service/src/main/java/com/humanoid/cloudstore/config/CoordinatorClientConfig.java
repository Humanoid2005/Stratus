package com.humanoid.cloudstore.config;

import io.netty.channel.ChannelOption;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.client.reactive.ReactorClientHttpConnector;
import org.springframework.web.reactive.function.client.WebClient;
import reactor.netty.http.client.HttpClient;

/** WebClient for all calls to the Coordinator. */
@Configuration
public class CoordinatorClientConfig {

	public static final String INTERNAL_TOKEN_HEADER = "X-Internal-Token";

	/**
	 * Only the connect timeout is bounded: uploads and downloads stream for as long as the object
	 * takes, and the Coordinator applies its own worker timeouts.
	 */
	@Bean
	public WebClient coordinatorWebClient(WebClient.Builder builder, RequestServiceProperties properties) {
		HttpClient httpClient = HttpClient.create().option(ChannelOption.CONNECT_TIMEOUT_MILLIS, 2000);
		return builder
				.baseUrl(properties.coordinatorUrl())
				.clientConnector(new ReactorClientHttpConnector(httpClient))
				.defaultHeader(INTERNAL_TOKEN_HEADER, properties.internalToken())
				.build();
	}
}
