package services

import "context"

func ResguardoAccess(ctx context.Context, userID int64, module string, manage bool) (bool, error) {
	if module != "patrullas" && module != "armamentos" {
		return false, nil
	}
	beta, err := IsBetaTester(ctx, userID)
	if err != nil || beta {
		return false, err
	}
	perms := []string{"configuracion.ver", "personal.ver", module + ".ver", "resguardos.ver"}
	if manage {
		perms = append(perms, "resguardos.gestionar")
	}
	return HasAllPermissions(ctx, userID, perms...)
}
