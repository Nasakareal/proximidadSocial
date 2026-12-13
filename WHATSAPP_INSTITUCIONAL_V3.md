# WhatsApp institucional v3

Actualización sobre el menú interactivo v2 y la API móvil. No requiere migraciones ni cambios de claves. Mantener WHATSAPP_INSTITUTIONAL_URL con el dominio HTTPS real.

## Consultas
- MENU abre una lista interactiva con opciones según permisos.
- ESTADISTICAS abre el selector de periodo; no devuelve automáticamente el histórico.
- Seleccionar mes o año abre una lista de los ocho últimos periodos con opción de escribir otro. Más periodos permite consultar trimestres, ayer, semana actual, últimos 30 días e histórico.
- Ejemplos: `estadsticas noviembre 2026`, `rango 01/11/2026 al 30/11/2026`, `del 1 al 15 de noviembre 2026`, `trimestre 3 2026`, `2026-11`, `año 2025`.
- Se incluyen ambos días del rango. Fechas de actividades se interpretan en America/Mexico_City y se consultan en UTC, igual que las gráficas web. El periodo en curso termina hoy; los periodos totalmente futuros son rechazados.
- Los informes incluyen actividades realizadas, asistencias registradas (no personas únicas), niños, alumnos, municipios, evidencia, ubicación, registros sin datos de asistencia, tres municipios y tipos de actividad principales, comparación con el periodo anterior de igual duración y enlace web con fechas. No se mezclan datos de pruebas ni registros eliminados.
- `EXPEDIENTE Mario` o `KARDEX Mario` devuelve directamente la ficha de personal: datos institucionales, asignaciones, incidencias vigentes, resguardos y documentos según permisos. Las coincidencias múltiples o aproximadas requieren seleccionar `EXPEDIENTE ID 123`. Con permisos de fotografías y archivos, se adjunta la última fotografía disponible. Los documentos se solicitan con el comando `EXPEDIENTE ID 123 ARCHIVO 456` incluido en la ficha y se envían como archivo, sin URL pública.
- `PATRULLA` muestra el inventario y `PATRULLA 0034` consulta la ficha exacta por número económico o placas, con resguardo y foto según permisos. `PATRULLA 0034 RESGUARDO` solicita el PDF registrado.
- `ARMAMENTO` muestra el inventario y `ARMAMENTO ABC123` consulta la ficha por matrícula y el resguardo autorizado.
- `AGENDA` muestra los próximos siete días; admite `AGENDA HOY`, `AGENDA MAÑANA`, `AGENDA SEMANA`, `AGENDA PRÓXIMA SEMANA` y rangos de fechas, incluidos los futuros, con el mismo ámbito de actividades que la web.
- `METAS` muestra el avance de las metas POA sin archivar del año actual; `METAS 2026` selecciona otro año. El cálculo conserva la fórmula institucional de la web.
- Los archivos enviados por WhatsApp permanecen como copias en el dispositivo receptor. Autorizar únicamente números institucionales de confianza; revocar un permiso no elimina archivos ya recibidos.
- AYUDA muestra ejemplos. El menú ciudadano no se modifica.

## Verificación
En el repositorio:

    go test ./handlers/citizenattention/... ./handlers/personal/... -count=1
    npm run types:check
    npm run build
    go build -o /tmp/proximidadSocial-new .

En producción después de desplegar: enviar MENU, seleccionar Estadísticas, elegir mes anterior y comprobar con el mismo periodo en la web. Probar un rango invertido, una fecha inválida, un mes bisiesto, una búsqueda con nombre mal escrito, una cuenta sin permiso de estadísticas y un teléfono no autorizado. Confirmar que las consultas directas exigen autorización, los documentos no se envían sin sus permisos y los enlaces web de estadísticas requieren sesión y que la consulta de un usuario limitado no devuelve estadísticas de otros usuarios. Revisar `journalctl -u proximidadsocial` (mensajes de menú v3).

Pruebas locales realizadas: funciones de comandos, fechas, listas interactivas y coincidencias aproximadas de nombres; análisis sintáctico de las dos vistas TSX. Compilación completa y pruebas MySQL/Meta pendientes en el entorno de producción o pruebas. No se considera verificado un informe hasta comparar resultados reales con la web.
