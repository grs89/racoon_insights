# 📖 Manual de Uso y Administración Local

Este documento es la guía operativa para usuarios y administradores que interactúan con la interfaz gráfica web y los endpoints de **Racoon**.

---

## 🧭 Navegación por la Interfaz de Usuario

### 1. Panel de Control Principal (Dashboard) — `/`
* **Mapa Global Interactivo**: Visualiza los centros de datos del mundo con marcadores animados.
  * 🔴 **Rojo (Outage / Crítico)**: Interrupción total o mayor del servicio.
  * 🟠 **Naranja (Degraded / Advertencia)**: Rendimiento degradado o interrupción parcial.
  * 🟢 **Verde (Operational)**: Todos los servicios monitoreados operan con normalidad.
* **Barra Lateral de Proveedores**: Lista rápida del estado de AWS, Azure, Google Cloud, GitHub, GitLab y Cloudflare con conteo de incidentes activos.
* **Panel de Incidentes Recientes**: Tarjetas interactivas que muestran la duración en tiempo real (`formatDuration`), tiempo relativo (`formatTimeAgo`), severidad y enlace a la página de status oficial.

---

### 2. Historial de Incidentes & Línea de Tiempo — `/history`
* **Timeline Visual**: Desplazamiento cronológico de eventos ordenados por fecha y hora.
* **Filtros por Proveedor**: Permite aislar incidentes de un único proveedor cloud.
* **Filtros por Estado**: Conmutar entre incidentes *Activos* (en investigación/monitoreo) o *Resueltos*.

---

### 3. Panel de Ajustes y Configuración — `/settings`
* **Intervalo de Polling**: Frecuencia en segundos (ej. 60s) con la que el backend consulta los proveedores.
* **Retención de Datos**: Días de conservación (ej. 30 días) antes de que el worker de purga elimine registros históricos antiguos.
* **Canales de Alerta**:
  * Botón **"Add Channel"**: Configura canales Slack, Teams, Webhook o Email.
  * Botón **"Test"**: Envía una notificación de prueba instantánea validada contra Anti-SSRF.
* **Reglas de Alerta**: Asocia proveedores y severidades a uno o varios canales de notificación.

---

## 🌓 Alternador Día / Noche (Theme Toggle)
En la esquina superior derecha del encabezado, el botón con icono de **Sol/Luna** conmuta instantáneamente entre:
* **Modo Oscuro (Dark Theme)**: Paleta ThousandEyes de alto contraste para centros de operaciones de red (NOC).
* **Modo Claro (Light Theme)**: Paleta diurna con fondos limpios y excelente legibilidad.
* **Persistencia**: La preferencia se almacena en el `localStorage` del navegador (`racoon-theme`).

---

## 🩺 Verificación de Estado mediante APIs

```bash
# Liveness Probe (comprobación rápida)
curl -s http://localhost:3000/api/v1/health

# Deep Readiness Probe (verifica conexión a PostgreSQL y latencia)
curl -s http://localhost:3000/api/v1/health/deep

# Estado en vivo de todos los proveedores
curl -s http://localhost:3000/api/v1/status
```
