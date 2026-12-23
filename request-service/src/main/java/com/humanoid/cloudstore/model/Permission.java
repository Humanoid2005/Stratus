package com.humanoid.cloudstore.model;

/** Bucket access levels, ordered so that a higher level includes the lower ones. */
public enum Permission {
	READ, WRITE, OWNER;

	public boolean allows(Permission required) {
		return ordinal() >= required.ordinal();
	}

	/** @return the permission, or null for null/unknown values */
	public static Permission parse(String value) {
		if (value == null) {
			return null;
		}
		try {
			return valueOf(value.toUpperCase());
		} catch (IllegalArgumentException e) {
			return null;
		}
	}
}
