# 🛡️ Estándares de Seguridad, Privacidad & DevSecOps

Este documento describe la arquitectura defensiva y las medidas de protección implementadas en **Racoon** para garantizar el cumplimiento de los más altos estándares de seguridad industrial.

---

## 🔒 1. Protección Anti-SSRF en Dos Capas (`internal/security`)

Para evitar que un atacante utilice la funcionalidad de alertas webhook para escanear redes internas o acceder a metadatos de nube:

```mermaid
flowchart TD
    A[URL de Webhook Ingresada] --> B{Capa 1: Sintaxis}
    B -->|Esquema no http/https o Hostname Prohibido| X[❌ HTTP 400 Rechazado]
    B -->|Sintaxis Válida| C[Capa 2: Resolución DNS]
    C -->|Lookup IP en tiempo de ejecución| D{¿IP en Rango Restringido?}
    D -->|Loopback 127.0.0.1, RFC 1918, Link-local, Multicast| X
    D -->|IP Pública Válida| E[✅ Petición Permitida & Despachada]
```

### Rangos Bloqueados:
* **Loopback**: `127.0.0.0/8`, `::1`
* **Privadas RFC 1918**: `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`
* **Link-Local & Cloud Metadata**: `169.254.0.0/16`, `169.254.169.254`, `metadata.google.internal`
* **Dominios Locales**: `.internal`, `.local`

---

## 🔑 2. Enmascaramiento de Secretos (Log & API Masking)

* **En Endpoints**: La API enmascara automáticamente tokens de Slack, secretos de webhooks y contraseñas SMTP en `GET /api/alerts/channels`:
  `https://hooks.slack.com/services/T00/B00/••••••••`
* **En Logs**: El logger estructurado `log/slog` nunca emite contraseñas ni payloads crudos en los registros JSON.

---

## 📦 3. Seguridad en Contenedores (Non-Root & Aislamiento)

* **Principio de Menor Privilegio**:
  * Gateway: `USER nginx` (UID 101).
  * Frontend: `USER nextjs` (UID 1001).
  * Backend: `USER appuser` (UID/GID `appgroup`/`appuser`).
* **Montajes de Solo Lectura**: `nginx.conf` montado en modo `:ro`.
* **Aislamiento de Red**: Únicamente el Gateway Nginx mapea puertos hacia el host. La base de datos y la API de Go no tienen puertos expuestos al exterior.

---

## ⚡ 4. CloudEvents v1.0 & Firmas Criptográficas

* **Estándar CNCF**: Todas las notificaciones salientes implementan la especificación **CloudEvents v1.0**.
* **Integridad Criptográfica**: Si el canal define un secreto, la petición incluye la cabecera:
  `X-Hub-Signature-256: sha256=<hex_hmac>`
  Permitiendo a los sistemas receptores validar la autenticidad del emisor.

---

## ⚖️ 5. Gobernanza y Retención Legal de Datos

* **Purga Automática**: El worker en segundo plano (`poller.StartRetentionWorker`) elimina físicamente registros de incidentes e historial de alertas resueltos con una antigüedad superior a `retention_days` (por defecto 30 días).
