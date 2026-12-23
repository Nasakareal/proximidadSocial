package feature_test

import (
	"net/url"
	"slices"
	"strconv"
	"testing"

	accesshandler "app/handlers/access"
	usershandler "app/handlers/users"
	"app/models"
	"app/services"
	"app/tests"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

func TestSuperAdminCanCreateAndManageAnotherSuperAdmin(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	actorID := userWithRole(t, ctx, "super_admin")
	actor, err := model.Find[models.User](ctx, actorID)
	if err != nil {
		t.Fatal(err)
	}
	superRoleID, err := db.SelectOne[int64](ctx, `SELECT id FROM roles WHERE name = 'super_admin'`)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&actor).Post("/settings/users", url.Values{
		"name":     {"Turno inválido"},
		"email":    {"turno.invalido@example.test"},
		"password": {"password-seguro-123"},
		"role_id":  {strconv.FormatInt(superRoleID, 10)},
		"turno":    {"TURNO NOCTURNO"},
	}).AssertInvalid("turno")

	client.ActingAs(&actor).Post("/settings/users", url.Values{
		"name":     {"Segunda Superadmin"},
		"email":    {"segunda.superadmin@example.test"},
		"password": {"password-seguro-123"},
		"role_id":  {strconv.FormatInt(superRoleID, 10)},
		"turno":    {"TURNO A"},
	}).AssertRedirect("/settings/users")

	targetID, err := db.SelectOne[int64](ctx, `SELECT id FROM users WHERE email = ?`, "segunda.superadmin@example.test")
	if err != nil {
		t.Fatal(err)
	}
	assignedRole, err := db.SelectOne[string](ctx, `
		SELECT r.name FROM role_user ru
		INNER JOIN roles r ON r.id = ru.role_id
		WHERE ru.user_id = ?
	`, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if assignedRole != "super_admin" {
		t.Fatalf("expected super_admin role, got %s", assignedRole)
	}

	page := client.ActingAs(&actor).Get("/settings/users").AssertOK().AssertInertia("Settings/Users/Index")
	users := page.Prop[[]usershandler.UserRow]("users")
	if !slices.ContainsFunc(users, func(user usershandler.UserRow) bool {
		return user.ID == targetID && user.SuperAdmin && user.CanManage
	}) {
		t.Fatal("expected the new super administrator to be visible and manageable")
	}
	roles := page.Prop[[]usershandler.RoleOption]("roles")
	if !slices.ContainsFunc(roles, func(role usershandler.RoleOption) bool {
		return role.ID == superRoleID && role.Name == "super_admin" && role.DisplayName == "Superadministrador"
	}) {
		t.Fatal("expected the Superadministrador role to be assignable with its distinct display name")
	}

	client.ActingAs(&actor).Put("/settings/users/"+strconv.FormatInt(targetID, 10), url.Values{
		"action": {"edit"},
		"name":   {"Superadmin Editada"},
		"email":  {"superadmin.editada@example.test"},
		"turno":  {"TURNO A"},
	}).AssertRedirect("/settings/users")

	client.AssertDatabaseHas("users", db.Values{
		"id":    targetID,
		"name":  "Superadmin Editada",
		"email": "superadmin.editada@example.test",
		"turno": "TURNO A",
	})
}

func TestSuperAdminCanCreateActivityCatalogOptionFromActivityList(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	actorID := userWithRole(t, ctx, "super_admin")
	actor, err := model.Find[models.User](ctx, actorID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&actor).Get("/activities").
		AssertOK().
		AssertInertia("Activities/Index").
		AssertProp("canCreateActivityCatalogs", true)

	client.ActingAs(&actor).Post("/settings/activity-catalogs/types", url.Values{
		"name":      {"Actividad creada desde listado"},
		"is_active": {"true"},
		"return_to": {"/activities"},
	}).AssertRedirect("/activities")

	client.AssertDatabaseHas("activity_types", db.Values{
		"name":    "Actividad creada desde listado",
		"is_test": false,
	})

	operativeID := userWithRole(t, ctx, "operativo")
	if _, err := db.Exec(ctx, `
		INSERT IGNORE INTO permission_role (permission_id, role_id)
		SELECT p.id, r.id FROM permissions p CROSS JOIN roles r
		WHERE p.name = 'catalogos_actividades.crear' AND r.name = 'operativo'
	`); err != nil {
		t.Fatal(err)
	}
	operative, err := model.Find[models.User](ctx, operativeID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&operative).Get("/activities").
		AssertOK().
		AssertInertia("Activities/Index").
		AssertProp("canCreateActivityCatalogs", true)
	client.ActingAs(&operative).Post("/settings/activity-catalogs/sectors", url.Values{
		"name":      {"Sector creado con permiso específico"},
		"is_active": {"true"},
		"return_to": {"/activities"},
	}).AssertRedirect("/activities")
}

func TestRolePageOnlyMarksAssignablePermissionsAsSelectable(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	actorID := userWithRole(t, ctx, "super_admin")
	actor, err := model.Find[models.User](ctx, actorID)
	if err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(&actor).Get("/settings/roles").AssertOK().AssertInertia("Settings/Access/Index")
	permissions := page.Prop[[]accesshandler.AccessRow]("permissions")
	permissionIDs := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		if services.IsDeletionPermission(permission.Name) {
			if permission.CanAssign {
				t.Fatalf("deletion permission %s must remain exclusive to super_admin", permission.Name)
			}
			continue
		}
		if permission.CanAssign {
			permissionIDs = append(permissionIDs, strconv.FormatInt(permission.ID, 10))
		}
	}
	if len(permissionIDs) == 0 {
		t.Fatal("expected assignable permissions")
	}

	roleID, err := db.SelectOne[int64](ctx, `SELECT id FROM roles WHERE name = 'administrativo'`)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{
		"name":         {"administrativo"},
		"display_name": {"Administrativo"},
		"description":  {"Administración institucional"},
		"is_active":    {"true"},
	}
	form["permission_ids[]"] = permissionIDs

	client.ActingAs(&actor).Put("/settings/roles/"+strconv.FormatInt(roleID, 10), form).
		AssertRedirect("/settings/roles")
}
