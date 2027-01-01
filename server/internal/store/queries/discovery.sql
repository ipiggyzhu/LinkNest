-- 自动转发现状采集 ---------------------------------------------------------

-- name: SaveDiscoverySnapshot :exec
INSERT INTO machine_discovery_snapshots (machine_id, scanned_at, raw)
VALUES ($1, $2, $3)
ON CONFLICT (machine_id) DO UPDATE SET scanned_at = EXCLUDED.scanned_at,
    raw = EXCLUDED.raw, updated_at = now();

-- name: ListDiscoverySnapshots :many
SELECT s.machine_id, m.host, s.scanned_at, s.raw
FROM machine_discovery_snapshots s JOIN machines m ON m.id = s.machine_id
ORDER BY m.host;
