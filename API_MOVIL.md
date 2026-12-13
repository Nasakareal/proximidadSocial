# API móvil institucional v1

Parche sobre los módulos y el ZIP de WhatsApp institucional del 12 de diciembre. No sustituye el cliente móvil ni crea tablas nuevas. Las rutas web conservan sus respuestas Inertia y las rutas nuevas bajo /api/v1 devuelven los mismos datos y validaciones en JSON (los archivos se descargan como binario).

## Autenticación

POST /api/v1/login con JSON: email, password, device_name, device_id, platform (android/ios), app_version. Guardar access_token en almacenamiento seguro del sistema operativo. En todas las llamadas autenticadas enviar Authorization: Bearer TOKEN y Accept: application/json; Content-Type: application/json cuando haya cuerpo. Nunca poner el token en URL. Usar HTTPS. /me devuelve rol y permisos; /logout revoca el token. Si una modificación de cuenta propia devuelve reauthenticate=true, borrar el token y volver a iniciar sesión. Los usuarios beta conservan sus rutas originales de actividades y no pueden usar las nuevas rutas institucionales.

## Rutas nuevas

| Método | URL | Handler |
|---|---|---|
| GET | `/api/v1/settings` | `settings.Index` |
| GET | `/api/v1/settings/users` | `usersHandler.Index` |
| POST | `/api/v1/settings/users` | `usersHandler.Store` |
| PUT | `/api/v1/settings/users/{id}` | `usersHandler.Update` |
| DELETE | `/api/v1/settings/users/{id}` | `usersHandler.Destroy` |
| GET | `/api/v1/settings/roles` | `access.RolesIndex` |
| POST | `/api/v1/settings/roles` | `access.RolesStore` |
| PUT | `/api/v1/settings/roles/{id}` | `access.RolesUpdate` |
| DELETE | `/api/v1/settings/roles/{id}` | `access.RolesDestroy` |
| GET | `/api/v1/settings/permissions` | `access.PermissionsIndex` |
| POST | `/api/v1/settings/permissions` | `access.PermissionsStore` |
| PUT | `/api/v1/settings/permissions/{id}` | `access.PermissionsUpdate` |
| DELETE | `/api/v1/settings/permissions/{id}` | `access.PermissionsDestroy` |
| GET | `/api/v1/settings/activity-catalogs` | `activitycatalogs.Index` |
| POST | `/api/v1/settings/activity-catalogs/sectors` | `activitycatalogs.SectorsStore` |
| PUT | `/api/v1/settings/activity-catalogs/sectors/{id}` | `activitycatalogs.SectorsUpdate` |
| DELETE | `/api/v1/settings/activity-catalogs/sectors/{id}` | `activitycatalogs.SectorsDestroy` |
| POST | `/api/v1/settings/activity-catalogs/types` | `activitycatalogs.TypesStore` |
| PUT | `/api/v1/settings/activity-catalogs/types/{id}` | `activitycatalogs.TypesUpdate` |
| DELETE | `/api/v1/settings/activity-catalogs/types/{id}` | `activitycatalogs.TypesDestroy` |
| GET | `/api/v1/settings/personal` | `personal.Index` |
| GET | `/api/v1/settings/personal/list` | `personal.List` |
| GET | `/api/v1/settings/personal/accounts` | `personal.Accounts` |
| POST | `/api/v1/settings/personal` | `personal.Store` |
| GET | `/api/v1/settings/personal/{id}` | `personal.Detail` |
| PUT | `/api/v1/settings/personal/{id}` | `personal.Update` |
| PUT | `/api/v1/settings/personal/{id}/archive` | `personal.Archive` |
| PUT | `/api/v1/settings/personal/{id}/account` | `personal.Link` |
| GET | `/api/v1/settings/personal/{id}/records/{section}` | `personal.Records` |
| POST | `/api/v1/settings/personal/{id}/records/{section}` | `personal.RecordStore` |
| PUT | `/api/v1/settings/personal/{id}/records/{section}/{record}` | `personal.RecordUpdate` |
| PUT | `/api/v1/settings/personal/{id}/records/{section}/{record}/archive` | `personal.RecordArchive` |
| GET | `/api/v1/settings/personal/{id}/records/{section}/{record}/file` | `personal.File` |
| GET | `/api/v1/settings/patrullas` | `patrullas.Index` |
| GET | `/api/v1/settings/patrullas/list` | `patrullas.List` |
| POST | `/api/v1/settings/patrullas` | `patrullas.Store` |
| GET | `/api/v1/settings/patrullas/{id}` | `patrullas.Detail` |
| PUT | `/api/v1/settings/patrullas/{id}` | `patrullas.Update` |
| PUT | `/api/v1/settings/patrullas/{id}/status` | `patrullas.Status` |
| POST | `/api/v1/settings/patrullas/{id}/files` | `patrullas.Upload` |
| GET | `/api/v1/settings/patrullas/{id}/files/{kind}/{photo}` | `patrullas.File` |
| DELETE | `/api/v1/settings/patrullas/{id}/files/{kind}/{photo}` | `patrullas.Remove` |
| GET | `/api/v1/settings/armamentos` | `armamentos.Index` |
| GET | `/api/v1/settings/armamentos/list` | `armamentos.List` |
| POST | `/api/v1/settings/armamentos` | `armamentos.Store` |
| GET | `/api/v1/settings/armamentos/{id}` | `armamentos.Detail` |
| PUT | `/api/v1/settings/armamentos/{id}` | `armamentos.Update` |
| PUT | `/api/v1/settings/armamentos/{id}/status` | `armamentos.Status` |
| GET | `/api/v1/settings/resguardos/{kind}/{scope}/{id}` | `resguardos.List` |
| GET | `/api/v1/settings/resguardos/{kind}/{scope}/{id}/options` | `resguardos.Options` |
| POST | `/api/v1/settings/resguardos/{kind}/{scope}/{id}` | `resguardos.Store` |
| PUT | `/api/v1/settings/resguardos/{kind}/{scope}/{id}/{record}/close` | `resguardos.Close` |
| GET | `/api/v1/settings/resguardos/{kind}/{scope}/{id}/{record}/file` | `resguardos.File` |
| GET | `/api/v1/citizen-attention` | `citizenattention.Index` |
| GET | `/api/v1/citizen-attention/list` | `citizenattention.List` |
| GET | `/api/v1/citizen-attention/{id}` | `citizenattention.Detail` |
| PUT | `/api/v1/citizen-attention/{id}` | `citizenattention.Update` |
| POST | `/api/v1/citizen-attention/{id}/reply` | `citizenattention.Reply` |
| GET | `/api/v1/gender-cases` | `gendercases.Index` |
| GET | `/api/v1/gender-cases/list` | `gendercases.List` |
| GET | `/api/v1/gender-cases/statistics` | `gendercases.Stats` |
| GET | `/api/v1/gender-cases/audit` | `gendercases.Audit` |
| GET | `/api/v1/gender-cases/staff` | `gendercases.StaffList` |
| POST | `/api/v1/gender-cases` | `gendercases.Store` |
| GET | `/api/v1/gender-cases/{id}` | `gendercases.Detail` |
| PUT | `/api/v1/gender-cases/{id}` | `gendercases.Update` |
| POST | `/api/v1/gender-cases/{id}/events` | `gendercases.AddEvent` |
| GET | `/api/v1/activities/goals` | `activities.GoalsIndex` |
| POST | `/api/v1/activities/goals` | `activities.GoalsStore` |
| PUT | `/api/v1/activities/goals/{id}` | `activities.GoalsUpdate` |
| DELETE | `/api/v1/activities/goals/{id}` | `activities.GoalsArchive` |
| GET | `/api/v1/activities/agenda` | `activities.AgendaIndex` |
| POST | `/api/v1/activities/agenda` | `activities.AgendaStore` |
| PUT | `/api/v1/activities/agenda/{id}` | `activities.AgendaUpdate` |
| PUT | `/api/v1/activities/agenda/{id}/complete` | `activities.APIAgendaComplete` |
| GET | `/api/v1/activities/statistics` | `activities.StatisticsIndex` |

## Convenciones

- Las rutas de índice de configuración devuelven metadatos y permisos; las rutas `/list` devuelven los registros. Los formularios y filtros son los mismos que los del frontend web; consultar los tipos Go y las páginas React existentes. Los campos `revision` siguen siendo obligatorios donde ya se exigían.
- Las rutas de expediente, fotos y archivos mantienen las autorizaciones y auditorías de los handlers existentes. Descargar binarios con el encabezado Bearer, no con una URL pública. Los resguardos conservan `kind` 1 (patrulla) o 2 (armamento) y `scope` 1 (bien) o 2 (personal).
- Las respuestas de escritura adaptadas devuelven JSON con `message` y estado 200; los handlers existentes conservan sus propios contratos y códigos. Refrescar el listado tras una escritura.
- En caso de 401 volver a autenticar; 403 no autorizado; 404 no disponible; 409 conflicto; 422 validación. No almacenar datos confidenciales ni adjuntos sin protección local; desactivar previsualizaciones sensibles y borrar cachés al cerrar sesión.
- El webhook WhatsApp conserva su ruta, verificación y configuración previa. La bandeja institucional usa sus handlers existentes. Gestión de cuentas beta se mantiene solo en web.

## Verificación previa a producción

1. `go test ./handlers/... ./mobilehttp/... ./routes/...`
2. `go build ./...`
3. `go run . route:list` y verificar prefijo api/v1.
4. Ejecutar pruebas de integración `go test ./tests/feature -run TestInstitutionalMobile` en una base de datos de pruebas aislada, nunca la de producción. Probar usuario autorizado y sin permisos, token revocado, beta y archivos.
5. Probar Android/iOS contra HTTPS antes de distribuir. No requiere migraciones adicionales propias de este parche; instalar las migraciones pendientes de los parches anteriores si no se han aplicado.

Compilación integral no ejecutada en el entorno de preparación por falta de Go 1.27 y dependencias.
