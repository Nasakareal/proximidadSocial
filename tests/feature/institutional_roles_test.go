package feature_test

import (
	"context"
	"testing"

	"app/services"
	"app/tests"

	"go.laravel.com/db"
)

func TestInstitutionalRolesHaveExpectedPermissionBoundaries(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, role := range []string{"super_admin", "administrativo", "operativo", "comandante_turno"} {
		count, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM roles WHERE name = ? AND is_active = 1`, role)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("expected active role %s", role)
		}
	}

	assertRoleDisplayName(t, ctx, "super_admin", "Superadministrador")
	assertRoleDisplayName(t, ctx, "administrativo", "Administrador")

	assertRolePermission(t, ctx, "administrativo", "configuracion.editar", true)
	assertRolePermission(t, ctx, "administrativo", "usuarios.ver", true)
	assertRolePermission(t, ctx, "administrativo", "usuarios.editar", false)
	assertRolePermission(t, ctx, "administrativo", "usuarios.crear", false)
	assertRolePermission(t, ctx, "administrativo", "roles.editar", false)
	assertRolePermission(t, ctx, "administrativo", "usuarios.eliminar", false)

	assertRolePermission(t, ctx, "operativo", "actividades.crear", true)
	assertRolePermission(t, ctx, "operativo", "actividades.ver_todas", false)
	assertRolePermission(t, ctx, "operativo", "configuracion.ver", false)

	assertRolePermission(t, ctx, "comandante_turno", "actividades.ver_equipo", true)
	assertRolePermission(t, ctx, "comandante_turno", "actividades.ver_todas", false)
	assertRolePermission(t, ctx, "comandante_turno", "violencia_genero.asignar", true)
	assertRolePermission(t, ctx, "comandante_turno", "configuracion.editar", false)
	assertRolePermission(t, ctx, "comandante_turno", "actividades.eliminar", false)

	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM permission_role pr
		INNER JOIN roles r ON r.id = pr.role_id
		INNER JOIN permissions p ON p.id = pr.permission_id
		WHERE r.name <> 'super_admin'
		AND (
			SUBSTRING_INDEX(p.name, '.', -1) = 'eliminar'
			OR SUBSTRING_INDEX(p.name, '.', -1) LIKE 'eliminar\_%'
		)
	`)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected no deletion permissions on non-administrator roles, got %d", count)
	}
}

func assertRoleDisplayName(t *testing.T, ctx context.Context, role, expected string) {
	t.Helper()

	displayName, err := db.SelectOne[string](ctx, `SELECT display_name FROM roles WHERE name = ?`, role)
	if err != nil {
		t.Fatal(err)
	}
	if displayName != expected {
		t.Fatalf("expected role %s to be displayed as %q, got %q", role, expected, displayName)
	}
}

func TestOnlySuperAdminReceivesDeletionAbilities(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	administrative := userWithRole(t, ctx, "administrativo")
	superAdmin := userWithRole(t, ctx, "super_admin")
	betaTester := userWithRole(t, ctx, services.BetaTesterRole)

	allowed, err := services.HasPermission(ctx, administrative, "usuarios.eliminar")
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("administrative role must not receive deletion abilities")
	}

	allowed, err = services.HasPermission(ctx, superAdmin, "usuarios.eliminar")
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("super administrator must receive deletion abilities")
	}

	allowed, err = services.IsSuperAdmin(ctx, betaTester)
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("beta tester must not be treated as a super administrator")
	}
}

func assertRolePermission(t *testing.T, ctx context.Context, role, permission string, expected bool) {
	t.Helper()

	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM permission_role pr
		INNER JOIN roles r ON r.id = pr.role_id
		INNER JOIN permissions p ON p.id = pr.permission_id
		WHERE r.name = ? AND p.name = ?
	`, role, permission)
	if err != nil {
		t.Fatal(err)
	}
	if (count > 0) != expected {
		t.Fatalf("expected %s permission %s to be %t", role, permission, expected)
	}
}

func userWithRole(t *testing.T, ctx context.Context, role string) int64 {
	t.Helper()

	result, err := db.Exec(ctx, `
		INSERT INTO users (name, email, password, created_at, updated_at)
		VALUES (?, ?, 'unused', NOW(), NOW())
	`, role, role+"@roles.test")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO role_user (user_id, role_id, created_at, updated_at)
		SELECT ?, id, NOW(), NOW() FROM roles WHERE name = ?
	`, userID, role); err != nil {
		t.Fatal(err)
	}

	return userID
}
