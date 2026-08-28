# 🌟 Catálogo de Características Técnicas & Flujos de Extensión

Este documento documenta exhaustivamente las capacidades técnicas de **Racoon** y proporciona instrucciones precisas para que los desarrolladores puedan extender el sistema (por ejemplo, agregando nuevos proveedores cloud o canales de alerta).

---

## 1. Scrapers de Proveedores Soportados

| Proveedor | Endpoint / Protocolo | Mecanismo de Parsing | Resolución Geográfica |
| :--- | :--- | :--- | :--- |
| **Amazon Web Services (AWS)** | `https://status.aws.amazon.com/rss/all.rss` | Parser XML/RSS nativo con extracción de GUIDs y títulos. | Mapeo automático de códigos de región AWS (`us-east-1`, `eu-west-1`, etc.). |
| **Microsoft Azure** | `https://status.azure.com/api/v2/status` | Parser HTML / JSON con categorización de componentes. | Mapeo de centros de datos de Azure (`eastus`, `westeurope`, etc.). |
| **Google Cloud (GCP)** | `https://status.cloud.google.com/incidents.json` | API JSON nativa de incidentes con historial de updates. | Regiones GCP (`us-central1`, `europe-west4`, etc.). |
| **GitHub** | `https://www.githubstatus.com/api/v2/summary.json` | Statuspage API (Incidents + Components). | Coordenadas globales de GitHub. |
| **GitLab** | `https://status.gitlab.com/1.0/status/...` | Status.io API (Incidents + Status Codes). | Coordenadas globales de GitLab. |
| **Cloudflare** | `https://www.cloudflarestatus.com/api/v2/summary.json` | Statuspage API (Edge POPS + Incidents). | Coordenadas de puntos de presencia mundiales (POPs). |

---

## 2. Cómo Agregar un Nuevo Proveedor Cloud

Para agregar un nuevo proveedor (ejemplo: *DigitalOcean*):

### Paso 1: Crear el Scraper en Go (`backend/internal/scraper/digitalocean.go`)
```go
package scraper

import (
	"racoon/backend/internal/geo"
)

func ScrapeDigitalOcean() ([]Incident, error) {
	// 1. Petición HTTP al status endpoint
	// 2. Parsear JSON o RSS
	// 3. Obtener coordenadas con geo.GetCoordinates("digitalocean", region)
	// 4. Retornar []Incident
	return nil, nil
}
```

### Paso 2: Registrar en el Poller (`backend/internal/poller/poller.go`)
En la función `PollAll(ctx)`:
```go
if p, ok := cfg.Providers["digitalocean"]; !ok || p.Enabled {
    wg.Add(1)
    go func() {
        defer wg.Done()
        incs, err := scraper.ScrapeDigitalOcean()
        if err == nil {
            s.updateProviderData("digitalocean", "DigitalOcean", incs)
            mu.Lock()
            collected = append(collected, incs...)
            mu.Unlock()
        }
    }()
}
```

### Paso 3: Registrar Coordenadas en `backend/internal/geo/geo.go`
```go
"nyc1": {Lat: 40.7128, Lon: -74.0060},
"ams3": {Lat: 52.3676, Lon: 4.9041},
```

---

## 3. Motor de Alertas y Despacho Multi-Canal

### Canales Soportados
1. **CloudEvents Webhook**: Despacha eventos en formato CNCF CloudEvents v1.0 con cabecera `Content-Type: application/cloudevents+json` y firma criptográfica `X-Hub-Signature-256`.
2. **Microsoft Teams**: Genera `MessageCards` enriquecidas con colores dinámicos según severidad y enlaces directos a la página oficial del incidente.
3. **Slack**: Formato con attachments enriquecidos y colores semánticos (Rojo: Crítico, Naranja: Warning, Azul: Info).
4. **Email SMTP**: Plantillas HTML automáticas con soporte TLS directo (puerto 465) o STARTTLS (puerto 587).

### Reglas de Alerta & Ventanas de Cooldown
* **Filtrado por Severidad**: Cada regla puede filtrar qué tipos de incidentes desea despachar (`critical`, `warning`, `informational`).
* **Cooldowns Anti-Spam**: Período configurable en minutos para evitar que el mismo incidente despache múltiples alertas repetidas.
