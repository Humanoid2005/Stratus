// Package model holds the coordinator's entities and API payloads.
package model

import "strings"

type Role string

const (
	RoleAdmin Role = "ADMIN"
	RoleUser  Role = "USER"
)

// Permission is a bucket access level; higher levels include the lower ones.
type Permission string

const (
	PermissionRead  Permission = "READ"
	PermissionWrite Permission = "WRITE"
	PermissionOwner Permission = "OWNER"
)

var permissionRank = map[Permission]int{PermissionRead: 1, PermissionWrite: 2, PermissionOwner: 3}

// Allows reports whether p includes required.
func (p Permission) Allows(required Permission) bool {
	return permissionRank[p] >= permissionRank[required]
}

// ParsePermission accepts READ, WRITE or OWNER in any case.
func ParsePermission(value string) (Permission, bool) {
	p := Permission(strings.ToUpper(value))
	_, ok := permissionRank[p]
	return p, ok
}

type ObjectStatus string

const (
	ObjectPending  ObjectStatus = "PENDING"
	ObjectComplete ObjectStatus = "COMPLETE"
	ObjectDeleting ObjectStatus = "DELETING"
)

type WorkerStatus string

const (
	WorkerAlive WorkerStatus = "ALIVE"
	WorkerDead  WorkerStatus = "DEAD"
)

type ReplicaStatus string

const (
	ReplicaPending ReplicaStatus = "PENDING"
	ReplicaOK      ReplicaStatus = "OK"
	ReplicaCorrupt ReplicaStatus = "CORRUPT"
	ReplicaStale   ReplicaStatus = "STALE"
)

// Values stored in chunks.codec.
const (
	CodecNone = "none"
	CodecZstd = "zstd"
)
