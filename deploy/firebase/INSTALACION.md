# Integración Firebase y captura diferida

Este ZIP es un parche de código fuente; extraer encima del repositorio backend existente, nunca reemplazar la carpeta completa. No incluye .env, credenciales privadas, datos, ni assets web. No desplegar la app móvil nueva hasta que la migración esté aplicada y se haya validado el backend.

## Validación local

En PowerShell, desde C:\wamp64\www\proximidadSocial:

```powershell
go build -o "$env:TEMP\proximidadSocial_check.exe" .
go vet ./...
```

La prueba `TestMobileActivityUUIDRetryDoesNotCreateOrOverwrite` debe ejecutarse únicamente con una base MySQL de pruebas descartable y configurada explícitamente; el proyecto usa RefreshDatabase. No ejecutarla contra producción ni datos locales que se quieran conservar.

## Servidor

Usar el procedimiento de despliegue habitual: revisar git diff, subir cambios, git pull, compilar Go (y frontend si hay cambios pendientes), respaldar base, detener el servicio, instalar el ejecutable nuevo como app.new, ejecutar `sudo -u proximidadsocial ./app.new migrate --force` desde /opt/proximidadsocial y solo si termina correctamente intercambiar app.new por app y reiniciar. Detener el timer durante despliegues posteriores. Mantener copia del binario anterior. El cambio de esquema crea tres tablas; no cambia los IDs de actividades existentes ni modifica los estados históricos. Si el comando de migración falla, no activar el ejecutable nuevo.

## Clave de Firebase Admin

La clave privada que se creó localmente está fuera del repositorio. Transferir mediante SCP a una ruta privada del usuario SSH y mover con `sudo install -o proximidadsocial -g proximidadsocial -m 600 ... /etc/proximidadsocial/firebase-admin.json`. Crear /etc/proximidadsocial primero con propietario/grupo y permisos adecuados. Eliminar la copia temporal después de comprobar que el servicio puede leerla. No copiar la clave al repositorio ni a public. Verificar usuario/grupo/WorkingDirectory del servicio original con `systemctl show proximidadsocial -p User -p Group -p WorkingDirectory -p EnvironmentFiles` y ajustar el servicio push si difiere. Si el servicio original usa un EnvironmentFile adicional, replicar esa configuración sin publicar sus valores. Se supone que la aplicación carga su configuración habitual desde /opt/proximidadsocial. 

Instalar el servicio y timer después de migrar y probar la app nueva:

```bash
cd /var/www/html/proximidadSocial
sudo install -m 644 deploy/firebase/proximidadsocial-push.service /etc/systemd/system/
sudo install -m 644 deploy/firebase/proximidadsocial-push.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl start proximidadsocial-push.service
sudo journalctl -u proximidadsocial-push.service -n 30 --no-pager
sudo systemctl enable --now proximidadsocial-push.timer
systemctl list-timers proximidadsocial-push.timer
```

El trabajador corre en Ubuntu, por lo que no genera tráfico móvil de sondeo. Detecta cambios en rol, permisos, turno y alcance del equipo mediante huella de acceso, y envía únicamente eventos al dispositivo afectado. Conserva las revocaciones de sesiones existentes. Los avisos de agenda son para responsable y supervisores con alcance de turno; los usuarios con acceso global no reciben avisos de toda la institución por defecto. Los avisos se deduplican por dispositivo/usuario/evento tras aceptación de Firebase; una caída entre envío y confirmación local puede repetir un aviso. Historial de 90 días, sin datos sensibles. Ventanas de recordatorio: 24 h, 1 h, 15 min, 1–2 h después. Los cambios de agenda recientes se detectan en una ventana de 10 minutos; una indisponibilidad prolongada podría omitir el aviso de cambio, pero no el registro en agenda.

## Sincronización segura

La API /me anuncia mobile_sync_version=1. El móvil nunca envía altas diferidas si el servidor no anuncia esa capacidad. POST /activities recibe client_uuid (UUID v4), captured_at y el formulario habitual. La transacción reserva una clave por usuario + modo de prueba + UUID, compara el hash del formulario y almacena el folio confirmado. Si se reintenta el mismo contenido, devuelve el mismo folio; si cambia el contenido, responde 422 sin editar el anterior. Las ediciones y realizaciones de agenda conservan rutas separadas y no pueden usar UUID de alta. No se borra la relación al eliminar una actividad. El sello temporal móvil queda en la tabla de envíos; se utiliza como fecha de actividad solo si el usuario tiene permiso de fecha manual y el sello es válido y de hasta siete días, dejando el origen documentado. En caso contrario se conserva la fecha de recepción y se registra el sello declarado.

Los borradores, capturas GPS y evidencia local pertenecen a altas nuevas. No se habilita edición offline de actividades de otros usuarios ni de expedientes, administración, agenda y demás módulos. La evidencia se adjunta solo después de recibir el folio real. El backend ya identifica fotos iguales por hash de contenido dentro de una actividad; se movió esa comprobación antes de la cuota beta para que un reintento de una foto ya guardada no duplique registros ni falle por haber alcanzado el límite.

## Pruebas antes de liberar

- Abrir sesión y descargar catálogos, abrir un formulario, escribir parcialmente, cerrar y reabrir; revisar que se conserva el último campo y texto.
- Activar modo avión, mantener ubicación GPS habilitada, capturar coordenadas al aire libre y domicilio manual, adjuntar fotos de prueba. Guardar: aparece pendiente sin folio del servidor.
- Recuperar red; revisar que el borrador confirmado recibe un único folio y las fotos quedan asociadas a ese folio. Repetir con una conexión intermitente.
- Revocar permiso antes de sincronizar: el backend rechaza la operación y el dispositivo conserva el pendiente; iniciar sesión nuevamente cuando sea necesario.
- Cambiar turno/rol en web, ejecutar el trabajador y comprobar acceso actualizado, también al reanudar si la notificación silenciosa no llegó.
- Programar/cancelar una actividad de prueba con horario próximo; comprobar aviso, historial y que no llega al usuario fuera de alcance.
- Confirmar que un operativo no consulta ni edita actividades ajenas; verificar beta separado de institucional.

Android usa JobScheduler solo para pendientes, además de eventos de conexión y reanudación. Android puede diferir el trabajo; si el usuario fuerza la detención o desactiva permisos, la app sincroniza al abrirse. No hay promesa de envío instantáneo en segundo plano. iOS todavía requiere APNs y una prueba de sus APIs/almacenamiento. La app mantiene el permiso de notificaciones visible de Android. No se incluye credencial Admin.
