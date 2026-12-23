package com.humanoid.cloudstore;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.boot.context.properties.ConfigurationPropertiesScan;

@SpringBootApplication
@ConfigurationPropertiesScan
public class CloudstoreApplication {

	public static void main(String[] args) {
		SpringApplication.run(CloudstoreApplication.class, args);
	}

}
