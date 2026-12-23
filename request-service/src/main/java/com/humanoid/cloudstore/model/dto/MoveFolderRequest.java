package com.humanoid.cloudstore.model.dto;

/** Moves the folder at {@code path} in {@code bucket} to {@code targetPath} in {@code targetBucket} (default: same bucket). */
public record MoveFolderRequest(String bucket, String path, String targetBucket, String targetPath) {
}
