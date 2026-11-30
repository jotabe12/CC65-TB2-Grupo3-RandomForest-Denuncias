# Historial de evidencias

Las evidencias oficiales, que son las que cita el informe, están en `tb2/evidencias/`. Esta carpeta guarda corridas anteriores o paralelas para que ninguna se pierda. Cada subcarpeta indica la versión del código y el equipo en que se ejecutó.

| Carpeta | Versión | Equipo | Contenido | Observación |
|---|---|---|---|---|
| `v3.0.1-tb2_i7-10700K/` | Etiqueta `v3.0.1-tb2` (commit `01539b4`) | Intel Core i7-10700K, 16 GB | `08_carga_api.*`, `03_resiliencia*`, `01_docker_compose_ps.txt` | **La prueba de carga no es válida en frío**: la pasada «cluster (consultas nuevas)» tiene `fromCache = 600` en los tres niveles. El script se ejecutó dos veces seguidas y la caché de Redis (TTL de 10 min) aún tenía las respuestas de la primera corrida, así que se midió la caché dos veces. La resiliencia sí es válida: con 2 nodos responde con 21 árboles y se recupera en 2.4 s. |
| `ensayo_2026-11-29_i7-10700K/` | `v3.0.1-tb2` (mismo código de la aplicación) | i7-10700K | `01_docker_compose_ps.txt`, `03_resiliencia*` | Repetición del 29/11/2026: con 2 nodos responde con 21 árboles y se recupera en 2.3 s, lo que confirma el resultado anterior. |
| `v3.0.2-tb2_karim_i7-10870H/` | Commit `b383121` (PR #36, etiqueta `v3.0.2-tb2`) | Intel Core i7-10870H, 31.9 GB (equipo de Karim) | `08_carga_api.*` | Primera medición con el script corregido: borra `tb2:pred:*` y verifica 0/600 aciertos de caché en frío y 600/600 en caliente. Con 100 clientes, p99 de 68.39 ms en frío y 17.40 ms con caché. |
| `v3.0.3-tb2_i7-10700K/` | Mismo script que la 3.0.2 (etiqueta `v3.0.3-tb2`) | i7-10700K (el equipo de la Tabla 61 del informe) | `08_carga_api.*` y la captura `24_carga_api.png` | **Es la medición oficial**, la misma que está en `evidencias/08_carga_api.*` y en el informe. Se ejecutó el 29/11/2026 y en frío dio 0/600 aciertos de caché y en caliente 600/600. Con 100 clientes, p99 de 70.40 ms en frío y 8.36 ms con caché. |

La carpeta `v3.0.1-tb2_i7-10700K/` también guarda la captura de etiquetas anterior (`30_tags.png`), tomada antes de crear `v3.0.2-tb2`.

El cambio de la versión 3.0.2 solo afecta a `scripts/08_carga_api.ps1`, `cmd/loadtest` (el año por defecto) y al servicio `loadtest` del compose. La API, los nodos y la interfaz tienen el mismo código que en la 3.0.1.
