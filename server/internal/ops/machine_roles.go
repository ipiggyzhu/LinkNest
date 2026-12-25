package ops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/change"
	"github.com/ipiggyzhu/linknest/server/internal/store"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
)

type MachineSetRoles struct{ d *Deps }

func (*MachineSetRoles) Kind() string      { return "machine.set_roles" }
func (*MachineSetRoles) Risk() change.Risk { return change.Normal }

type machineRolesParams struct {
	Machine string    `json:"machine"`
	Roles   *[]string `json:"roles"`
}

type machineRolesResolved struct {
	Host        string   `json:"host"`
	BeforeRoles []string `json:"before_roles"`
	AfterRoles  []string `json:"after_roles"`
}

func lockMachineRoles(ctx context.Context, q *db.Queries, host string) ([]string, error) {
	if err := q.LockMachineRoleHost(ctx, host); err != nil {
		return nil, err
	}
	row, err := q.LockMachineRoles(ctx, host)
	if store.IsNotFound(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	return row.Roles, nil
}

func (o *MachineSetRoles) Plan(ctx context.Context, q *db.Queries, raw json.RawMessage) (*change.Draft, error) {
	p, err := decode[machineRolesParams](raw)
	if err != nil {
		return nil, err
	}
	host := strings.TrimSpace(p.Machine)
	if host == "" {
		return nil, apierr.BadRequest("missing_machine", "缺少机器名")
	}
	if p.Roles == nil {
		return nil, apierr.BadRequest("missing_roles", "缺少 roles；传空数组可清除标签")
	}
	after, err := normalizeMachineRoles(*p.Roles)
	if err != nil {
		return nil, err
	}
	before := []string{}
	current, roleErr := q.GetMachineRoles(ctx, host)
	roleExists := roleErr == nil
	if roleExists {
		before = current.Roles
	} else if !store.IsNotFound(roleErr) {
		return nil, roleErr
	}
	m, machineErr := q.GetMachineByHost(ctx, host)
	var targets []change.Target
	if store.IsNotFound(machineErr) {
		nodes, err := q.ListNodes(ctx)
		if err != nil {
			return nil, err
		}
		found := roleExists
		for _, node := range nodes {
			if node.Host != host {
				continue
			}
			found = true
			targets = append(targets, nodeTarget(node))
		}
		if !found {
			return nil, apierr.NotFound("machine_not_found", "机器 %s 未登记，也没有承载节点", host).
				WithHint("先接入机器或为它创建节点，再设置角色标签")
		}
	} else if machineErr != nil {
		return nil, machineErr
	} else {
		targets = []change.Target{machineTarget(m)}
	}
	if slices.Equal(before, after) {
		return nil, apierr.Conflict("nothing_to_change", "机器 %s 的角色标签没有变化", host)
	}
	return &change.Draft{
		Summary:  fmt.Sprintf("设置机器 %s 的角色标签", host),
		Steps:    []string{fmt.Sprintf("机器 %s 的角色标签：%s → %s", host, machineRoleLabel(before), machineRoleLabel(after))},
		Diff:     []change.DiffEntry{{Field: "机器角色", Before: before, After: after}},
		Targets:  targets,
		Resolved: machineRolesResolved{Host: host, BeforeRoles: before, AfterRoles: after},
	}, nil
}

func (o *MachineSetRoles) Apply(ctx context.Context, q *db.Queries, raw json.RawMessage) (any, error) {
	p, err := decode[machineRolesResolved](raw)
	if err != nil {
		return nil, err
	}
	current, err := lockMachineRoles(ctx, q, p.Host)
	if err != nil {
		return nil, err
	}
	if !slices.Equal(current, p.BeforeRoles) {
		return nil, apierr.Conflict("machine_roles_changed", "机器 %s 的角色标签在预演后已变化", p.Host).
			WithHint("重新预演后再应用")
	}
	if len(p.AfterRoles) == 0 {
		if err := q.DeleteMachineRoles(ctx, p.Host); err != nil {
			return nil, err
		}
		return map[string]any{"host": p.Host, "roles": []string{}}, nil
	}
	row, err := q.SetMachineRoles(ctx, db.SetMachineRolesParams{Host: p.Host, Roles: p.AfterRoles})
	if err != nil {
		return nil, err
	}
	return map[string]any{"host": row.Host, "roles": row.Roles}, nil
}

func machineRoleLabel(roles []string) string {
	if len(roles) == 0 {
		return "无"
	}
	labels := make([]string, len(roles))
	for i, role := range roles {
		if role == "front" {
			labels[i] = "前置"
		} else if role == "landing" {
			labels[i] = "落地"
		}
	}
	return strings.Join(labels, "、")
}

// normalizeMachineRoles validates and sorts the machine roles used by the wiring UI.
func normalizeMachineRoles(roles []string) ([]string, error) {
	set := map[string]bool{}
	for _, role := range roles {
		role = strings.ToLower(strings.TrimSpace(role))
		if role != "front" && role != "landing" {
			return nil, apierr.BadRequest("invalid_machine_role", "机器角色 %q 无效", role).
				WithHint("roles 只能包含 front 和 landing")
		}
		set[role] = true
	}
	out := make([]string, 0, len(set))
	for role := range set {
		out = append(out, role)
	}
	slices.Sort(out)
	return out, nil
}

// machineLinkCode creates a stable route code for one front/landing pair.
func machineLinkCode(front, landing string) string {
	frontKey := strings.ToLower(strings.TrimSpace(front))
	landingKey := strings.ToLower(strings.TrimSpace(landing))
	digest := sha256.Sum256([]byte(frontKey + "\x00" + landingKey))
	return "link-" + machineCodePart(frontKey) + "-" + machineCodePart(landingKey) + "-" + hex.EncodeToString(digest[:8])
}

func machineCodePart(host string) string {
	var b strings.Builder
	separator := false
	for _, r := range host {
		valid := r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
		if valid {
			if separator && b.Len() > 0 {
				if b.Len() >= 15 {
					break
				}
				b.WriteByte('-')
			}
			if b.Len() >= 16 {
				break
			}
			separator = false
			b.WriteRune(r)
			continue
		}
		separator = true
	}
	part := strings.Trim(b.String(), "-")
	if part == "" {
		return "machine"
	}
	return part
}
