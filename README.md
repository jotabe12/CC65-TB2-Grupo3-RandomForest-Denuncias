# SIDPOL · Random Forest distribuido para modalidades de denuncia

[![CI](https://github.com/jotabe12/CC65-TB2-Grupo3-RandomForest-Denuncias/actions/workflows/ci.yml/badge.svg)](https://github.com/jotabe12/CC65-TB2-Grupo3-RandomForest-Denuncias/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)

Proyecto del curso **CC65 / 1ACC0065 Programación Concurrente y Distribuida** (UPC, 2026-2, Grupo 3), entregado en
noviembre de 2026. Es un sistema distribuido en Go que entrena un **Random Forest** sobre las denuncias policiales del
**SIDPOL (MININTER)** y la población proyectada del **INEI** para responder una pregunta de impacto social: en qué
distritos de Lima Metropolitana y Callao, en qué mes y para qué delitos de calle conviene priorizar el patrullaje
preventivo, y a cuántas personas cubre esa priorización.

> **La versión final está en [`tb2/`](tb2/)** ([README del TB2](tb2/README.md)). Las carpetas de la raíz, `pc4/` y
> `pc4-mejora/` son los entregables anteriores (PC3 y PC4) y se conservan como historial.

![Arquitectura del TB2](tb2/evidencias/arquitectura-tb2.png)

## Resultados (prueba 2026, [`tb2/evidencias/`](tb2/evidencias/))

| Qué | Resultado |
|---|---|
| Datos | 376,715 filas agregadas (7,509,690 denuncias nacionales, ene-2018 a sep-2026) → **1,987,556 denuncias de Lima y Callao** |
| Modelo final | 32 árboles en 3 nodos; prueba con las 164,221 denuncias de 2026 |
| Exactitud | **49.10 %** (top-3 **88.32 %**), F1 macro 0.1834 |
| Líneas base | Clase mayoritaria **38.82 %**; persistencia (modalidad más frecuente de los 12 meses previos) **49.02 %** |
| Speedup del entrenamiento | 5,821 ms (1 nodo × 1 goroutine) → 231 ms (3 nodos × 8 goroutines) = **25.18×** |
| Carga de la API | 100 clientes concurrentes, 600 consultas, **0 errores**; p95 59 ms sin caché y 7 ms con Redis |
| Calidad | `go vet` sin observaciones; `go test -race` en cada push ([CI](.github/workflows/ci.yml)) |

**Lectura honesta:** el modelo supera con claridad a la clase mayoritaria, pero apenas a la persistencia (49.10 % frente
a 49.02 %); su valor está sobre todo en el top-3. El speedup entre nodos es superlineal porque cada nodo entrena sobre
1/N de los datos (shard *k mod N*); el análisis de Karp-Flatt está en `06_speedup.csv`. La PC3 reportaba una exactitud
mayor porque la franja horaria se imputaba a partir de la clase real (fuga de información); el TB2 retiró esa variable y
usa partición temporal (2018–2024 → 2025 para elegir variables; prueba única 2018–2025 → 2026).

## Arquitectura y concurrencia

- **Cargador concurrente** (`internal/dataset`): lector con búfer → canal con *backpressure* → Worker Pool de goroutines →
  recolector que conserva el orden.
- **Entrenamiento distribuido** (`internal/forest`, `internal/worker`, `internal/cluster`): coordinador TCP en estrella con
  fan-out/fan-in hacia 3 nodos ML. La denuncia *k* va al shard *k mod N* (estratificado); cada nodo entrena su bloque de
  árboles CART con un Worker Pool y el coordinador combina las probabilidades por voto suave ponderado. Un test comprueba
  que el bosque distribuido da exactamente las mismas probabilidades que los mismos árboles en un solo proceso.
- **API concentradora** (`internal/api`): REST + WebSocket (RFC 6455, `internal/ws`), JWT HS256 y contraseñas con
  PBKDF2-HMAC-SHA256 (`internal/auth`), roles `admin` y `analista`, CORS con lista blanca, límite de intentos de login,
  cuotas, métricas del sistema y logs por nodo.
- **Persistencia y caché:** MongoDB (usuarios, entrenamientos, predicciones, reportes) y Redis (caché con TTL).
- **Frontend:** SPA en React servida por nginx (impacto social, plan de patrullaje, predicción, entrenamiento, evaluación,
  clúster y logs).
- **Despliegue:** Docker Compose con 7 contenedores en 3 redes (frontend, clúster y datos internas).

## Cómo ejecutarlo

Requisitos: Go 1.24+ y, para el sistema completo, Docker Desktop.

```powershell
cd tb2
.\scripts\01_levantar.ps1   # genera .env con claves aleatorias, construye, levanta y entrena
```

La aplicación queda en <http://localhost:8080> y Swagger en <http://localhost:8080/swagger>. Detalles, usuarios de
demostración y scripts de evidencias en el [README del TB2](tb2/README.md).

## Cómo testear

```powershell
cd tb2
Copy-Item "..\DATASET_Denuncias Policiales - Enero 2018 a Septiembre 2026.csv" data\   # sin el CSV, algunos tests se saltan
go vet ./...
go test -race -count=1 -timeout 20m ./...
```

`-race` necesita cgo (en Windows, un `gcc` en el PATH). Sin él, el mismo chequeo corre en Linux en
[GitHub Actions](https://github.com/jotabe12/CC65-TB2-Grupo3-RandomForest-Denuncias/actions/workflows/ci.yml) en cada
push y pull request a `main`.

## Estructura

| Carpeta | Contenido |
|---|---|
| [`tb2/`](tb2/) | **Entrega final:** coordinador, nodos ML, API, SPA, Docker Compose, OpenAPI, Postman, scripts y evidencias |
| [`pc4-mejora/`](pc4-mejora/) | PC4 mejorada: 32 árboles en 3 shards, métricas p50/p95/p99 y prueba de resiliencia |
| [`pc4/`](pc4/) | PC4: primer clúster con coordinador HTTP/TCP, 3 nodos, MongoDB y Redis |
| `main.go` | PC3: pipeline concurrente y Random Forest local (`go run main.go -h`) |
| `capturas-ejecucion/`, `*.docx` | Evidencias e informes de cada entrega |

## Equipo

| Integrante | GitHub |
|---|---|
| Karim Samanamud | [KarimS21](https://github.com/KarimS21) |
| Tomás Pastor Salazar | [magic-tps](https://github.com/magic-tps) |
| Juan Diego Sánchez | [jotabe12](https://github.com/jotabe12) · [jotade-2](https://github.com/jotade-2) |

Este repositorio es un fork de
[magic-tps/PC03-ProgramacionConcurrenteYDistribuida](https://github.com/magic-tps/PC03-ProgramacionConcurrenteYDistribuida).
Fuentes de datos: SIDPOL (Ministerio del Interior, Plataforma Nacional de Datos Abiertos) e INEI; ver
[`tb2/data/FUENTE.md`](tb2/data/FUENTE.md).

---

## English summary

**SIDPOL** is a distributed **Random Forest** written in Go for the Concurrent and Distributed Programming course at UPC
(Lima, Peru; delivered November 2026). It classifies **1,987,556 police reports from Lima and Callao** to help prioritize
preventive patrols by district and month.

- **Concurrency:** buffered reader → channel with backpressure → goroutine worker pool; a TCP coordinator fans training out
  to 3 ML nodes (stratified *k mod N* shards) and merges their trees by weighted soft voting, which a test proves equal to
  single-process training.
- **System:** REST + WebSocket API with JWT and PBKDF2, MongoDB, Redis cache, React SPA behind nginx, 7 Docker containers.
- **Results on the 2026 hold-out set:** 49.10 % accuracy and 88.32 % top-3, against a 38.82 % majority baseline and a
  49.02 % persistence baseline (the model barely beats persistence); 25.18× training speedup; 100 concurrent clients with
  0 errors.
- **CI:** `go vet` and `go test -race` on every push and pull request.

The final version lives in [`tb2/`](tb2/); run it with `tb2/scripts/01_levantar.ps1` (Docker) and test it with
`go test -race ./...` from `tb2/`.
