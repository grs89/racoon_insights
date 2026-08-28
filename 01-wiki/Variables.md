# 🔧 Diccionario de Variables de Entorno & Configuración

Este documento detalla todas las variables de entorno utilizadas por los microservicios de **Racoon**, sus valores por defecto, obligatoriedad y su impacto en la infraestructura.

---

## 📋 Variables de Infraestructura (`docker-compose.yml`)

| Variable | Tipo | Valor por Defecto | Obligatoria | Repercusión en Infraestructura |
| :--- | :--- | :--- | :--- | :--- |
| `PORT` | `int` | `3000` | No | Puerto principal expuesto por el Gateway Nginx hacia la máquina host para la UI web. |
| `HTTP_PORT` | `int` | `80` | No | Puerto HTTP alternativo expuesto por el Gateway Nginx hacia el host. |
| `POSTGRES_DB` | `string` | `racoon` | No | Nombre de la base de datos relacional creada en el contenedor PostgreSQL. |
| `POSTGRES_USER` | `string` | `racoon` | No | Usuario administrativo de PostgreSQL. |
| `POSTGRES_PASSWORD` | `string` | `racoon_secret` | No | Contraseña del usuario administrativo de PostgreSQL. |

---

## ⚙️ Variables del Backend Go (`racoon-backend`)

| Variable | Tipo | Valor por Defecto | Obligatoria | Propósito Técnico |
| :--- | :--- | :--- | :--- | :--- |
| `DATABASE_URL` | `string` | `postgres://racoon:racoon_secret@postgres:5432/racoon?sslmode=disable` | Sí | Cadena de conexión JDBC/PostgreSQL utilizada por el pool `pgxpool`. |
| `PORT` | `int` | `8080` | No | Puerto TCP en el que el servidor Echo escucha conexiones HTTP dentro de la red interna. |

---

## 🌐 Variables del Frontend Next.js (`racoon-frontend`)

| Variable | Tipo | Valor por Defecto | Obligatoria | Propósito Técnico |
| :--- | :--- | :--- | :--- | :--- |
| `GO_BACKEND_URL` | `string` | `http://backend:8080` | Sí | URL de red interna de Docker utilizada por los routers tRPC para comunicarse con la API de Go. |
| `PORT` | `int` | `3000` | No | Puerto TCP en el que el servidor Node.js/Next.js standalone escucha internamente. |
| `HOSTNAME` | `string` | `0.0.0.0` | No | Interfaz de red de escucha del runtime Node.js. |
| `NEXT_TELEMETRY_DISABLED` | `int` | `1` | No | Desactiva la telemetría anónima de Next.js hacia servidores externos. |

---

## 🗄️ Parámetros en Base de Datos (`config` Table)

Estos parámetros se gestionan dinámicamente desde la interfaz web (`/settings`) y se persisten en la tabla `config`:

| Campo | Tipo | Valor por Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `poll_interval` | `int` | `60` | Frecuencia de scraping periódico en segundos para consultar AWS, Azure, GCP, GitHub, etc. |
| `retention_days` | `int` | `30` | Ventana temporal en días tras la cual los incidentes resueltos y logs se purgan físicamente. |
| `notifications_enabled` | `bool` | `true` | Interruptor global para pausar o habilitar el despacho de alertas hacia canales externos. |
| `providers_config` | `jsonb` | `{...}` | Configuración específica por proveedor (regiones filtradas, servicios seleccionados, etc.). |
