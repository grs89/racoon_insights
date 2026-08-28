# 🗺️ Racoon — Roadmap Tecnológico & Plan de Evolución

Este documento planifica las iniciativas estratégicas, mejoras de arquitectura, optimizaciones de rendimiento y la matriz de auditoría de seguridad para **Racoon**.

> **Última sincronización y revisión:** 2026-08-28 | **Total Iniciativas:** 6

---

## 🎯 Resumen de Iniciativas

| # | Iniciativa | Tendencia | Prioridad | Estado |
|---|------------|-----------|-----------|--------|
| 1 | **Arquitectura 3-Tier con Nginx Gateway Unprivileged** | Infraestructura / Hardening | Alta | ✅ Completado |
| 2 | **Telemetría y Sondas de Salud Profundas (Deep Health Probes)** | Observabilidad / Resiliencia | Alta | ✅ Completado |
| 3 | **Seguridad Defensiva Anti-SSRF y CloudEvents v1.0** | Seguridad / EDA | Alta | ✅ Completado |
| 4 | **Exportador de Métricas Prometheus (`/metrics`)** | Observabilidad / Telemetría | Media | ⏳ Planificado |
| 5 | **Transmisión de Eventos en Tiempo Real con SSE / WebSockets** | Experiencia de Usuario / Frontend | Media | ⏳ Planificado |
| 6 | **Scrapers para Proveedores Adicionales (Vercel, Supabase, Datadog)** | Cobertura Cloud / Scraping | Baja | ⏳ Planificado |

---

## 🚀 Detalle de Iniciativas

### 1. Arquitectura 3-Tier con Nginx Gateway Unprivileged
* **Idea**: Implementar un proxy inverso centralizado (`nginxinc/nginx-unprivileged:alpine`) en modo solo lectura (`:ro`) y aislar la base de datos y la API de Go en la red interna `racoon_network`.
* **Tendencia**: Zero Trust Network Architecture & Container Hardening.
* **Aplicación**: Ejecutado en Docker Compose con usuarios no privilegiados (`appuser` y `nextjs`).

### 2. Telemetría y Sondas de Salud Profundas
* **Idea**: Inyectar `X-Correlation-ID` en cada solicitud, generar logs JSON estructurados con `log/slog` y exponer la sonda `GET /health/deep` que mide la latencia a PostgreSQL en milisegundos.
* **Tendencia**: Distributed Tracing & Observability Standards.
* **Aplicación**: Integrado en el router de Echo en `internal/api/router.go`.

### 3. Seguridad Defensiva Anti-SSRF y CloudEvents v1.0
* **Idea**: Validación en dos fases (sintaxis + resolución DNS contra RFC 1918) en webhooks salientes, firma HMAC-SHA256 y formato estándar CNCF CloudEvents v1.0.
* **Tendencia**: Event-Driven Architecture (EDA) & OWASP Anti-SSRF.
* **Aplicación**: Implementado en `internal/security/ssrf.go` y `internal/alerts/senders.go`.

### 4. Exportador de Métricas Prometheus
* **Idea**: Exponer endpoint `/metrics` en formato OpenMetrics/Prometheus para permitir el scraping de métricas de disponibilidad y latencia por parte de Prometheus y Grafana.
* **Tendencia**: SRE / Observability Ecosystem.
* **Aplicación**: Próxima iteración en el backend de Go.

### 5. Transmisión de Eventos en Tiempo Real con SSE / WebSockets
* **Idea**: Actualizar el mapa y los incidentes en el navegador en tiempo real mediante Server-Sent Events (SSE) reduciendo la necesidad de polling periódico en el frontend.
* **Tendencia**: Real-Time Streaming Web Applications.
* **Aplicación**: Próxima iteración en la capa tRPC / SSE de Next.js.

### 6. Scrapers para Proveedores Adicionales
* **Idea**: Añadir scrapers nativos para Vercel Status, Supabase Status y Datadog Status.
* **Tendencia**: Multi-Cloud Ecosystem Expansion.
* **Aplicación**: Paquete `internal/scraper`.

---

## 🛡️ Auditoría de Seguridad & Cumplimiento (DevSecOps)

<div align="center">
  <img src="https://img.shields.io/badge/Security--Audit-Compliant-success?style=for-the-badge&logo=security&logoColor=white&color=00c853" alt="Security Badge"/>
  <img src="https://img.shields.io/badge/DevSecOps-GitLab_Ready-blue?style=for-the-badge&logo=gitlab&logoColor=white" alt="DevSecOps Badge"/>
  <img src="https://img.shields.io/badge/Milestone-Hardening-orange?style=for-the-badge" alt="Milestone Badge"/>
</div>

### 1. Resumen Ejecutivo de Seguridad 📋
Este apartado consolida el estado de seguridad tanto del **código de aplicación** (Go / TypeScript) como de la **infraestructura y despliegue** (Docker / Nginx), alineado a los estándares **`secure-coding-standards`** y **`docker-infrastructure`**.

### 2. Matriz de Fortificación y Remediaciones

| ID | Componente / Archivo | Tipo / Vulnerabilidad | Severidad | Solución Aplicada | GitLab Labels | Estado |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `SEC-01` | `internal/security/ssrf.go` | SSRF en Webhooks (`CWE-918`) | `Critical` | Validación de 2 capas: sintaxis y DNS/IP check contra RFC 1918 y loopbacks. | `~"security" ~"critical" ~"sast"` | ✅ Resuelto |
| `SEC-02` | `internal/alerts/senders.go` | Integridad de Webhook | `High` | Firmas criptográficas HMAC-SHA256 (`X-Hub-Signature-256`) y CloudEvents v1.0. | `~"security" ~"high"` | ✅ Resuelto |
| `SEC-03` | `internal/api/alerts.go` | Fuga de Credenciales (`CWE-200`) | `High` | Enmascaramiento de tokens de Slack y contraseñas SMTP en respuestas de la API. | `~"security" ~"high"` | ✅ Resuelto |
| `SEC-04` | `backend/Dockerfile` | Ejecución como Root (`CWE-250`) | `High` | Creación y uso del usuario sin privilegios `USER appuser`. | `~"security" ~"iac" ~"hardening"` | ✅ Resuelto |
| `SEC-05` | `frontend/Dockerfile` | Ejecución como Root (`CWE-250`) | `High` | Ejecución de Next.js standalone bajo `USER nextjs` (UID 1001). | `~"security" ~"iac"` | ✅ Resuelto |
| `SEC-06` | `docker-compose.yml` | Exposición de Puertos en Host | `Medium` | Aislamiento en `racoon_network`, solo Gateway expone puertos hacia el exterior. | `~"security" ~"iac"` | ✅ Resuelto |

---

### 3. Tareas y Épicas de Seguridad para GitLab (Quick Import) 🦊

#### 📋 Épica / Milestone: `[SEC-M1] Fortificación y Hardening de Seguridad`
- [x] **[SEC-01]** Implementar protección Anti-SSRF en dos capas para webhooks salientes.
- [x] **[SEC-02]** Despachar eventos bajo estándar CloudEvents v1.0 con firmas HMAC-SHA256.
- [x] **[SEC-03]** Enmascarar credenciales y URLs sensibles en endpoints REST de canales.
- [x] **[SEC-04]** Configurar contenedores de Backend y Frontend bajo usuarios `non-root`.
- [x] **[SEC-05]** Aislar base de datos y backend detrás de Nginx Gateway en red privada Docker.
- [ ] **[SEC-06]** Integrar escaneo automatizado SAST (`gosec` / `npm audit`) en GitLab CI.

```markdown
<!-- Plantilla de Issue para GitLab (Copiar y pegar en Nuevo Issue) -->
### 🎯 Descripción del Issue
Fortificación de seguridad y remediación de vulnerabilidad detectada en auditoría DevSecOps.

### 🔍 Detalles del Hallazgo
- **Componente / Archivo:** `internal/security/ssrf.go`
- **Vulnerabilidad / Riesgo:** Server-Side Request Forgery (SSRF) en envío de webhooks.
- **Impacto:** Posible escaneo de red interna o acceso a endpoints de metadatos de nube.

### 🛠️ Acciones Requeridas
- [x] Implementar validación sintáctica de URL (solo http/https).
- [x] Resolver DNS y comprobar contra rangos RFC 1918 y 169.254.169.254.
- [x] Añadir suite de pruebas unitarias de bypass y bloqueo.

/milestone %"Hardening & Security"
/label ~"security" ~"DevSecOps" ~"vulnerability" ~"type::hardening"
/weight 2
```

---

### 4. Pipeline de Validación DevSecOps 🚀
```mermaid
flowchart LR
    A[Code Push / MR] --> B(Linters & Formatters)
    B --> C(SAST: Gosec & ESLint)
    C --> D(IaC Hardening Check)
    D --> E(SCA: go.sum & package.json)
    E -->|Fallo Detectado| F[Bloquear Despliegue / Alerta]
    E -->|Pasó Exitosamente| G[Despliegue Docker 3-Tier]
```
