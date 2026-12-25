-- Machine roles are labels keyed by the stable machine host name. A host may have both roles.

-- name: ListMachineRoles :many
SELECT host, roles, updated_at FROM machine_roles ORDER BY host;

-- name: GetMachineRoles :one
SELECT host, roles, updated_at FROM machine_roles WHERE host = $1;

-- name: LockMachineRoles :one
SELECT host, roles, updated_at FROM machine_roles WHERE host = $1 FOR UPDATE;

-- name: LockMachineRoleHost :exec
SELECT pg_advisory_xact_lock(hashtextextended($1, 0));

-- name: SetMachineRoles :one
INSERT INTO machine_roles (host, roles) VALUES ($1, $2)
ON CONFLICT (host) DO UPDATE SET roles = EXCLUDED.roles, updated_at = now()
RETURNING host, roles, updated_at;

-- name: DeleteMachineRoles :exec
DELETE FROM machine_roles WHERE host = $1;
