# 🧠 Memoria de Contexto Activo (Active Context) — Racoon

Este archivo almacena el estado cognitivo persistente, decisiones arquitectónicas críticas (ADR), bitácora de sesiones y tareas pendientes para el equipo y los asistentes de IA.

---

## 1. Estado Actual y Foco 🎯
* **Foco Actual**: Documentación unificada (`project-documentation`), estándares de seguridad (`secure-coding-standards`), y fortificación de infraestructura (`docker-infrastructure`).
* **Rama Activa**: `main`
* **Último Hito Alcanzado**: Implementación de arquitectura 3 capas con Nginx Gateway unprivileged, suite completa de 109 tests (66 Go + 43 TypeScript), Two-Layer Anti-SSRF, CloudEvents v1.0, deep health probes y documentación trilingüe.
* **Archivos Clave Activos**:
  * `docker-compose.yml` (Orquestación 3-Tier)
  * `backend/internal/alerts/senders.go` (CloudEvents v1.0, Anti-SSRF, HMAC)
  * `backend/internal/telemetry/logging.go` (X-Correlation-ID & slog JSON)
  * `backend/internal/api/router.go` (Probes & REST endpoints)
  * `frontend/src/lib/theme-provider.tsx` (Tema Día/Noche)

---

## 2. Arquitectura y Decisiones Críticas (ADR Corto) 🏛️

### ADR-01: Arquitectura de 3 Capas Desacoplada con Nginx Unprivileged Gateway
* **Decisión**: Aislar todos los servicios en una red privada `racoon_network` y usar `nginxinc/nginx-unprivileged:alpine` como único punto de entrada público expuesto al host en los puertos `80` y `3000`.
* **Por qué**: Reduce drásticamente la superficie de ataque, centraliza cabeceras de seguridad OWASP y previene accesos directos a la base de datos o backend.
* **Alternativas Descartadas**: Exponer puertos individuales (`5432`, `8080`, `3000`) directamente al host.

### ADR-02: Manejo de Slices Vacíos en Go para tRPC y Null-Safety
* **Decisión**: Usar explícitamente `make([]T, 0)` en lugar de `nil` slices en todas las funciones del backend Go.
* **Por qué**: Go serializa `nil` slices como `null` en JSON, lo cual causaba errores `TypeError: Cannot read properties of null` en las consultas de tRPC del frontend cuando las tablas estaban vacías.
* **Lección Aprendida**: Inicializar siempre los slices de retorno como arreglos vacíos `[]` en APIs consumidas por clientes tipados.

### ADR-03: Two-Layer Anti-SSRF en Despacho de Webhooks
* **Decisión**: Validar esquema sintáctico (`http`/`https`) y resolver DNS para bloquear IPs privadas (RFC 1918), loopbacks (`127.0.0.1`), link-local (`169.254.169.254`) y dominios `.internal`.
* **Por qué**: Protege contra ataques SSRF cuando los usuarios configuran webhooks de alerta.

---

## 3. Bitácora de Sesiones (Session Log) 📝

* **2026-08-28 (Sesión 4 — Documentación & Seguridad)**:
  - Creado `README.md` trilingüe estructurado (🇨🇴 ES, 🇺🇸 EN, 🇧🇷 PT) con insignias y diagramas Mermaid oficiales.
  - Creada wiki interna `01-wiki/` con 10 documentos exhaustivos y guía pedagógica `Onboarding.md`.
  - Creado `ROADMAP.md` con tabla de 5 columnas, iniciativas y auditoría DevSecOps lista para GitLab.
* **2026-08-28 (Sesión 3 — Backend Best Practices & Hardening)**:
  - Implementado `telemetry.CorrelationMiddleware` con inyección de `X-Correlation-ID` y `X-Response-Time-Ms`.
  - Implementado logging estructurado nativo `log/slog` en JSON.
  - Implementada sonda profunda `GET /health/deep` con verificación de latencia de PostgreSQL.
  - Implementado estándar CloudEvents v1.0 y firmas `X-Hub-Signature-256` en webhooks.
  - Implementado worker de purga periódica por retención (`retention_days`).
* **2026-08-28 (Sesión 2 — Testing & Docker Infrastructure)**:
  - Creada suite de pruebas unitarias en Go (66 tests) y en Frontend Jest (43 tests).
  - Implementada arquitectura 3-tier con Nginx Gateway unprivileged `:ro`.
  - Configurados usuarios `USER appuser` (Go) y `USER nextjs` (Next.js).
* **2026-08-28 (Sesión 1 — Core Features & Multi-Cloud Scrapers)**:
  - Desarrollados scrapers para AWS, Azure, Google Cloud, GitHub, GitLab y Cloudflare.
  - Diseñado mapa planisferio interactivo D3 / TopoJSON y tema Día/Noche.

---

## 4. Caja de Ideas y Optimización de Recursos (Ideas Backlog) 💡
1. **Soporte para Nuevos Proveedores**: Añadir scrapers para Vercel, Supabase y Datadog Status.
2. **Exportador Prometheus**: Exponer métricas de incidentes en `/metrics` para integración con Grafana.
3. **WebSockets en Tiempo Real**: Enviar actualizaciones de incidentes por Server-Sent Events (SSE) o WebSocket al frontend para evitar polling periódico.

---

## 5. Próximos Pasos (Next Steps) 📌
- [x] Aplicar estándar `project-documentation` (README trilingüe + 01-wiki + ROADMAP).
- [x] Aplicar estándar `docker-infrastructure` (Gateway 3-Tier + Non-root + Healthchecks).
- [x] Aplicar estándar `backend-best-practices` (SSRF + CloudEvents + Slog + Deep Probes).
- [ ] Implementar exportador de métricas Prometheus `/metrics` para scraping desde Grafana.
