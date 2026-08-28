# 🏗️ Arquitectura y Diseño Técnico del Sistema

Este documento describe con rigor técnico los patrones de diseño, componentes desacoplados, modelo de datos y flujos de información de **Racoon**.

---

## 🏛️ Diagrama de Arquitectura en 5 Capas

```mermaid
graph TB
    classDef extern fill:#D5A6BD,stroke:#7A1E55,stroke-width:2px,color:#000
    classDef service fill:#85C1E9,stroke:#1A5276,stroke-width:2px,color:#000
    classDef db fill:#A9DFBF,stroke:#1E8449,stroke-width:2px,color:#000
    classDef notify fill:#FAD7A0,stroke:#CA6F1E,stroke-width:2px,color:#000
    classDef infra fill:#D2B4DE,stroke:#6C3483,stroke-width:2px,color:#000

    subgraph L1["① Fuentes Externas & Scrapers"]
        direction LR
        AWS["AWS Health Dashboard RSS"]:::extern
        AZ["Azure Status Page"]:::extern
        GCP["GCP Incidents API (JSON)"]:::extern
        GH["GitHub Statuspage"]:::extern
        GL["GitLab Status.io"]:::extern
        CF["Cloudflare Statuspage"]:::extern
    end

    subgraph L2["② Capa Perimetral & Gateway"]
        direction LR
        GW["racoon-gateway<br/>Nginx Unprivileged (:ro)"]:::infra
    end

    subgraph L3["③ Capa de Presentación (Frontend)"]
        direction LR
        UI["racoon-frontend<br/>Next.js 15 Standalone (USER nextjs)"]:::service
        MAP["D3 / TopoJSON Engine<br/>Geolocalización Vectorial"]:::service
        TRPC["tRPC BFF Router<br/>src/server/routers/"]:::service
    end

    subgraph L4["④ Capa de Lógica de Negocio & Persistencia (Backend)"]
        direction LR
        API["Echo v4 REST Router<br/>internal/api/"]:::service
        POLL["Concurrent Poller Engine<br/>internal/poller/"]:::service
        ALERT["Alert Dispatch Engine<br/>internal/alerts/"]:::service
        DB[("PostgreSQL 16<br/>racoon_postgres_data")]:::db
        CLEAN["Retention Cleaner<br/>internal/poller/retention.go"]:::service
    end

    subgraph L5["⑤ Canales de Alerta & Telemetría"]
        direction LR
        SL["Slack Webhook"]:::notify
        TM["MS Teams Card"]:::notify
        WH["CloudEvents v1.0 (HMAC)"]:::notify
        EM["Email SMTP"]:::notify
    end

    L1 -->|"Goroutines concurrentes"| POLL
    GW -->|"HTTP :80/:3000"| UI
    GW -->|"/api/v1/"| API
    UI --> TRPC
    TRPC -->|"HTTP/JSON"| API
    POLL -->|"Upsert de incidentes"| DB
    POLL -->|"Nuevos incidentes"| ALERT
    ALERT -->|"Two-Layer Anti-SSRF"| L5
    CLEAN -->|"Purga de retención"| DB
    API <-->|"pgxpool"| DB
```

---

## 🧩 Descripción de Componentes Principales

### 1. Gateway Perimetral (`racoon-gateway`)
* **Imagen**: `nginxinc/nginx-unprivileged:alpine`.
* **Seguridad**: Ejecutado como usuario sin privilegios `nginx` (UID 101). Configuración montada como solo lectura (`:ro`).
* **Función**: Único punto de contacto con el exterior en los puertos `80` y `3000`. Enruta `/` hacia el Frontend y `/api/v1/` directamente hacia la API de Go. Aplica cabeceras de seguridad OWASP y compresión Gzip.

### 2. Capa Frontend (`racoon-frontend`)
* **Tecnología**: Next.js 15 (App Router) + React 19 + TypeScript + Tailwind CSS.
* **BFF (Backend for Frontend)**: Implementa `@trpc/server` para comunicar los componentes cliente con el backend Go mediante contratos fuertemente tipados.
* **Renderizado Geográfico**: Motor vectorial con `d3-geo` y `topojson-client` que dibuja el mapa mundial y calcula proyecciones esféricas a coordenadas cartesianas de pantalla.

### 3. Capa Backend & Poller (`racoon-backend`)
* **Tecnología**: Go 1.23 + Echo v4.
* **Poller Concurrente**: Utiliza `sync.WaitGroup` y goroutines para consultar en paralelo a los 6 proveedores sin generar cuellos de botella.
* **Store en Memoria**: Mantiene una copia ultrarrápida del estado de cada proveedor para responder consultas en submilisegundos.
* **Motor de Alertas**: Evalúa severidades contra reglas configuradas en base de datos y gestiona ventanas de enfriamiento (*cooldowns*) por incidente.

### 4. Capa de Base de Datos (`racoon-postgres`)
* **Tecnología**: PostgreSQL 16 Alpine.
* **Connection Pooling**: Configurado con `pgxpool` (25 conexiones máximas, reciclaje a 30m, keep-alive de 1h).
* **Migraciones**: Ejecutadas automáticamente de forma atómica mediante `embed.FS`.

---

## 🗄️ Modelo Relacional de Base de Datos

```mermaid
erDiagram
    incidents ||--o{ alert_history : triggers
    alert_rules ||--o{ alert_history : records
    alert_channels }|--|{ alert_rules : linked_via_array

    incidents {
        text id PK
        text provider
        text service
        text region
        text title
        text description
        text status
        text severity
        double_precision lat
        double_precision lon
        timestamptz started_at
        timestamptz resolved_at
        text source_url
        jsonb raw_data
        timestamptz updated_at
    }

    alert_channels {
        text id PK
        text name
        text type
        jsonb config
        boolean enabled
        timestamptz created_at
        timestamptz updated_at
    }

    alert_rules {
        text id PK
        text name
        text provider
        text_array severity_filter
        text_array channel_ids
        boolean enabled
        integer cooldown_minutes
        timestamptz created_at
        timestamptz updated_at
    }

    alert_history {
        text id PK
        text rule_id
        text incident_id
        text channel_id
        text channel_name
        text provider
        text incident_title
        timestamptz sent_at
        boolean success
        text response
    }

    config {
        integer id PK
        integer poll_interval
        integer retention_days
        boolean notifications_enabled
        jsonb providers_config
        timestamptz updated_at
    }
```
