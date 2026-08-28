<!-- START_BADGES -->
<div align="center">
  <img src="https://img.shields.io/badge/Status-Active-success?style=for-the-badge" alt="Status">
  <img src="https://img.shields.io/badge/Go-1.23-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/Next.js-15-000000?style=for-the-badge&logo=nextdotjs&logoColor=white" alt="Next.js">
  <img src="https://img.shields.io/badge/Docker-3--Tier-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker">
  <img src="https://img.shields.io/badge/Junior--Friendly-Yes-blue?style=for-the-badge&logo=opsgenie" alt="Junior Friendly">
  <img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License">
</div>
<!-- END_BADGES -->

<div align="center">
  <img src="01-wiki/assets/logo.png" width="90" height="90" alt="Racoon Logo" style="border-radius: 18px; margin-bottom: 8px;" />
  <h1>Racoon — Cloud Health & Incident Monitor</h1>
  <p>
    <a href="#español">🇨🇴 Español</a> | 
    <a href="#english">🇺🇸 English</a> | 
    <a href="#português">🇧🇷 Português</a>
  </p>
</div>

<div align="center">
  <img src="01-wiki/assets/dashboard_preview.png" alt="Racoon Dashboard Preview" width="95%" style="border-radius: 12px; box-shadow: 0 10px 40px rgba(0,0,0,0.4); margin-bottom: 24px;" />
</div>

---

<h2 id="español">🇨🇴 Español</h2>

### Descripción del Proyecto
**Racoon** es una plataforma enterprise de observabilidad multi-nube y monitorización continua de incidentes de infraestructura global. Inspirada en la estética y funcionalidad de herramientas de telemetría líderes como ThousandEyes Outage Map, Racoon rastrea en tiempo real el estado de los principales proveedores tecnológicos (**AWS, Microsoft Azure, Google Cloud, GitHub, GitLab y Cloudflare**), geolocaliza fallas en un mapa mundial interactivo (D3 / TopoJSON), despacha alertas instantáneas estandarizadas con **CloudEvents v1.0** (Slack, Teams, Webhook, Email) y opera bajo una arquitectura de 3 capas contenerizada y fortificada (Zero-Config web setup).

### 🌟 Características Principales
* 🗺️ **Mapa Mundial de Interrupciones en Tiempo Real**: Visualización interactiva con proyección GeoNatural (D3 / TopoJSON), marcadores pulsantes por severidad y panel de radar global.
* ☁️ **Soporte Multi-Proveedor Exhaustivo**:
  * **AWS**: Parser RSS oficial y Health Dashboard con resolución de regiones y servicios.
  * **Microsoft Azure**: Scraper de status.azure.com con soporte para zonas globales.
  * **Google Cloud**: API oficial de incidentes GCP (`incidents.json`) con severidades mapeadas.
  * **GitHub, GitLab y Cloudflare**: Integración con APIs de Statuspage y Status.io.
* 🌓 **Sistema Dual Día / Noche (Theme Provider)**: Interfaz de usuario conmutador claro/oscuro de alto contraste con persistencia en `localStorage`.
* 🚨 **Motor de Alertas y Despacho Multi-Canal**: Soporte para Webhooks (estándar CloudEvents v1.0 y firmas HMAC-SHA256), Microsoft Teams (MessageCards), Slack y Correo SMTP con periodos de enfriamiento (*cooldowns*).
* 🛡️ **Seguridad Defensiva & DevSecOps**: Protección Anti-SSRF en dos capas, enmascaramiento automático de secretos, usuarios no privilegiados en Docker (`USER appuser` / `USER nextjs`), y proxy inverso centralizado Nginx.
* 🧪 **Suite Completa de Pruebas Automatizadas**: 66 tests unitarios en Go y 43 tests en TypeScript/Jest con React Testing Library.

### 🏗️ Arquitectura Técnica de Alto Nivel
```mermaid
graph TB
    classDef extern fill:#D5A6BD,stroke:#7A1E55,stroke-width:2px,color:#000
    classDef service fill:#85C1E9,stroke:#1A5276,stroke-width:2px,color:#000
    classDef db fill:#A9DFBF,stroke:#1E8449,stroke-width:2px,color:#000
    classDef notify fill:#FAD7A0,stroke:#CA6F1E,stroke-width:2px,color:#000
    classDef infra fill:#D2B4DE,stroke:#6C3483,stroke-width:2px,color:#000

    subgraph L1["① Fuentes Externas & Cloud Providers"]
        direction LR
        AWS["AWS Health RSS"]:::extern
        AZ["Azure Status"]:::extern
        GCP["GCP Status API"]:::extern
        GH["GitHub Status"]:::extern
        GL["GitLab Status"]:::extern
        CF["Cloudflare Status"]:::extern
    end

    subgraph L2["② Capa Perimetral & Presentación"]
        direction LR
        GW["racoon-gateway<br/>Nginx Unprivileged (:ro)"]:::infra
        UI["racoon-frontend<br/>Next.js 15 + tRPC + Tailwind"]:::service
    end

    subgraph L3["③ Capa de Aplicación & Persistencia"]
        direction LR
        API["racoon-backend<br/>Go 1.23 API & Poller"]:::service
        DB[("PostgreSQL 16<br/>racoon_postgres_data")]:::db
        RET["Retention Purge Worker<br/>internal/poller"]:::service
    end

    subgraph L4["④ Canales de Notificación"]
        direction LR
        SL["Slack Webhook"]:::notify
        TM["MS Teams Card"]:::notify
        WH["CloudEvents v1.0 (HMAC)"]:::notify
        EM["Email SMTP"]:::notify
    end

    L1 -->|"Scraping & Polling"| API
    GW -->|"HTTP :80/:3000"| UI
    GW -->|"/api/v1/"| API
    UI <-->|"tRPC queries"| API
    API <-->|"pgxpool"| DB
    API -->|"Eventos"| L4
    RET -->|"Purga programada"| DB
```

### 🔄 Diagrama de Secuencia (Flujo de Detección y Alerta)
```mermaid
sequenceDiagram
    autonumber
    participant Poller as Poller Engine (Go)
    participant Cloud as Cloud Status Pages
    participant DB as PostgreSQL 16
    participant Engine as Alert Engine
    participant Channel as Slack / Teams / Webhook

    Poller->>Cloud: Scrape periódico (RSS / JSON / Statuspage)
    Cloud-->>Poller: Estado actual de servicios & incidentes
    Poller->>DB: Upsert de incidentes (started_at, status, severity)
    Poller->>Engine: Evaluar incidentes contra reglas activas
    Engine->>Engine: Validar Cooldowns & Anti-SSRF (DNS/IP)
    Engine->>Channel: Despachar CloudEvent v1.0 con HMAC-SHA256
    Channel-->>Engine: Confirmación de entrega (200 OK)
    Engine->>DB: Registrar en alert_history (audit log)
```

### 💻 Stack Tecnológico
| Capa / Layer | Tecnología / Technology | Descripción / Description |
| :--- | :--- | :--- |
| **Gateway** | Nginx Unprivileged (`1.31-alpine`) | Proxy inverso perimetral con cabeceras OWASP, gzip y aislamiento de red. |
| **Frontend** | Next.js 15 + React 19 + TypeScript | UI interactiva, BFF con tRPC, Tailwind CSS, Lucide Icons y tema Día/Noche. |
| **Map Engine** | D3-Geo + TopoJSON + React Simple Maps | Renderizado vectorial de planisferio y geolocalización de centros de datos. |
| **Backend** | Go 1.23 (Golang) + Echo v4 | API asíncrona no bloqueante, poller concurrente, telemetría `slog` JSON y probes. |
| **Base de Datos** | PostgreSQL 16 (Alpine) | Persistencia relacional, migraciones SQL embebidas y pool `pgxpool`. |
| **Seguridad** | Two-Layer Anti-SSRF + HMAC-SHA256 | Validación estricta de esquemas/IPs y firmas criptográficas de webhooks. |

### 📋 Requisitos Previos
* Docker Desktop 24+ o Docker Engine con Docker Compose v2.
* 2 GB de memoria RAM libre.
* Puertos locales libres: `3000` (o `80`).

### 🛠️ Instrucciones de Despliegue & Inicio Rápido
```bash
# 1. Clonar el repositorio
git clone https://github.com/grs89/racoon_insights.git
cd racoon_insights

# 2. Levantar la pila completa con Docker Compose
docker compose up -d --build

# 3. Acceder al Wizard de Configuración inicial (Zero-Config)
# Abre tu navegador en: http://localhost:3000
```

### 🧪 Ejecución de Pruebas Automatizadas
```bash
# Pruebas de Backend (Go 1.23)
cd backend && go test ./internal/... -v

# Pruebas de Frontend (TypeScript / Jest)
cd frontend && npm test
```

### 📄 Licencia
Este proyecto está bajo la Licencia MIT.

---

<h2 id="english">🇺🇸 English</h2>

### Project Description
**Racoon** is an enterprise-grade multi-cloud observability and incident monitoring platform. Inspired by leading network telemetry dashboards like the ThousandEyes Outage Map, Racoon tracks global service disruptions across top cloud providers (**AWS, Microsoft Azure, Google Cloud, GitHub, GitLab, and Cloudflare**) in real time, geolocates outages on an interactive world map (D3 / TopoJSON), dispatches standardized **CloudEvents v1.0** alerts (Slack, Teams, Webhook, SMTP), and runs on a fortified 3-tier containerized architecture with zero-configuration web setup.

### 🌟 Key Features
* 🗺️ **Real-Time Global Outage Map**: Interactive world map with GeoNatural projection (D3 / TopoJSON), pulsing severity markers, and status overview.
* ☁️ **Exhaustive Multi-Cloud Support**:
  * **AWS**: Official Health RSS scraper with automated region/service resolution.
  * **Microsoft Azure**: Status page scraper with global datacenter mapping.
  * **Google Cloud**: Native GCP incidents API integration (`incidents.json`).
  * **GitHub, GitLab & Cloudflare**: Statuspage and Status.io integrations.
* 🌓 **Dual Day/Night Theme**: High-contrast dark and light mode toggle with `localStorage` persistence.
* 🚨 **Multi-Channel Alert Dispatcher**: CloudEvents v1.0 webhooks with HMAC-SHA256 signing, MS Teams MessageCards, Slack, and SMTP email with spam cooldowns.
* 🛡️ **Defensive Security & DevSecOps**: Two-layer Anti-SSRF verification, secret masking, non-root containers (`USER appuser` / `USER nextjs`), and Nginx Gateway.
* 🧪 **Full Automated Test Coverage**: 66 unit tests in Go and 43 unit tests in TypeScript/Jest.

### 🏗️ Technical Architecture
```mermaid
graph TB
    classDef extern fill:#D5A6BD,stroke:#7A1E55,stroke-width:2px,color:#000
    classDef service fill:#85C1E9,stroke:#1A5276,stroke-width:2px,color:#000
    classDef db fill:#A9DFBF,stroke:#1E8449,stroke-width:2px,color:#000
    classDef notify fill:#FAD7A0,stroke:#CA6F1E,stroke-width:2px,color:#000
    classDef infra fill:#D2B4DE,stroke:#6C3483,stroke-width:2px,color:#000

    subgraph L1["① External Sources & Cloud Status"]
        direction LR
        AWS["AWS Health RSS"]:::extern
        AZ["Azure Status"]:::extern
        GCP["GCP Incidents API"]:::extern
        GH["GitHub Status"]:::extern
        GL["GitLab Status"]:::extern
        CF["Cloudflare Status"]:::extern
    end

    subgraph L2["② Presentation & Perimeter Tier"]
        direction LR
        GW["racoon-gateway<br/>Nginx Unprivileged (:ro)"]:::infra
        UI["racoon-frontend<br/>Next.js 15 + tRPC + Tailwind"]:::service
    end

    subgraph L3["③ Application & Storage Tier"]
        direction LR
        API["racoon-backend<br/>Go 1.23 API & Poller"]:::service
        DB[("PostgreSQL 16<br/>racoon_postgres_data")]:::db
        RET["Retention Cleaner<br/>internal/poller"]:::service
    end

    subgraph L4["④ Alert Dispatch Channels"]
        direction LR
        SL["Slack Webhook"]:::notify
        TM["MS Teams MessageCard"]:::notify
        WH["CloudEvents v1.0 (HMAC)"]:::notify
        EM["Email SMTP"]:::notify
    end

    L1 -->|"Scraping & Polling"| API
    GW -->|"HTTP :80/:3000"| UI
    GW -->|"/api/v1/"| API
    UI <-->|"tRPC queries"| API
    API <-->|"pgxpool"| DB
    API -->|"Alerts"| L4
    RET -->|"Purge"| DB
```

### 💻 Technology Stack
| Layer | Technology | Description |
| :--- | :--- | :--- |
| **Gateway** | Nginx Unprivileged (`1.31-alpine`) | Edge reverse proxy with OWASP security headers, gzip, and network isolation. |
| **Frontend** | Next.js 15 + React 19 + TypeScript | Interactive UI, tRPC BFF, Tailwind CSS, Lucide Icons, Day/Night theme. |
| **Map Engine** | D3-Geo + TopoJSON + React Simple Maps | Vector globe rendering with datacenter coordinate lookups. |
| **Backend** | Go 1.23 + Echo v4 | Non-blocking asynchronous API, concurrent poller, `slog` JSON telemetry, and probes. |
| **Database** | PostgreSQL 16 (Alpine) | Relational persistence, embedded migrations, and resilient connection pooling. |
| **Security** | Two-Layer Anti-SSRF + HMAC-SHA256 | Strict scheme/IP validation and cryptographic webhook integrity signing. |

### 📋 Prerequisites
* Docker Desktop 24+ or Docker Engine with Docker Compose v2.
* 2 GB available RAM.
* Available ports: `3000` (or `80`).

### 🛠️ Deployment & Quick Start
```bash
# 1. Clone repository
git clone https://github.com/grs89/racoon_insights.git
cd racoon_insights

# 2. Build and launch with Docker Compose
docker compose up -d --build

# 3. Access Web UI
# Open your browser at: http://localhost:3000
```

### 🧪 Running Automated Tests
```bash
# Go Backend Tests
cd backend && go test ./internal/... -v

# Frontend Jest Tests
cd frontend && npm test
```

### 📄 License
Released under the MIT License.

---

<h2 id="português">🇧🇷 Português</h2>

### Descrição do Projeto
O **Racoon** é uma plataforma corporativa de observabilidade multi-nuvem e monitoramento contínuo de incidentes de infraestrutura global. Inspirado na interface do ThousandEyes Outage Map, o Racoon monitora em tempo real a integridade dos principais provedores (**AWS, Microsoft Azure, Google Cloud, GitHub, GitLab e Cloudflare**), geolocaliza falhas em um mapa mundial interativo (D3 / TopoJSON), envia alertas com o padrão **CloudEvents v1.0** (Slack, Teams, Webhook, E-mail) e opera sob uma arquitetura de 3 camadas em Docker com configuração web zero-config.

### 🌟 Principais Recursos
* 🗺️ **Mapa Global de Incidentes em Tempo Real**: Visualização vetorial interativa (D3 / TopoJSON) com marcadores pulsantes por gravidade.
* ☁️ **Suporte Multi-Nuvem Completo**:
  * **AWS**: Parser de RSS oficial com resolução de regiões e serviços.
  * **Microsoft Azure**: Scraper de status global de data centers.
  * **Google Cloud**: Integração com a API nativa de incidentes GCP (`incidents.json`).
  * **GitHub, GitLab e Cloudflare**: Integração com APIs Statuspage e Status.io.
* 🌓 **Tema Dual Dia / Noite**: Alternador claro/escuro de alto contraste com persistência no `localStorage`.
* 🚨 **Motor de Alertas Multi-Canal**: Webhooks com padrão CloudEvents v1.0 e assinatura HMAC-SHA256, Microsoft Teams, Slack e SMTP.
* 🛡️ **Segurança Defensiva e DevSecOps**: Proteção Anti-SSRF em duas camadas, mascaramento de segredos, contêineres sem privilégios (`USER appuser` / `USER nextjs`) e Nginx Gateway.
* 🧪 **Suíte Completa de Testes**: 66 testes unitários em Go e 43 testes em TypeScript/Jest.

### 🏗️ Arquitetura Técnica
```mermaid
graph TB
    classDef extern fill:#D5A6BD,stroke:#7A1E55,stroke-width:2px,color:#000
    classDef service fill:#85C1E9,stroke:#1A5276,stroke-width:2px,color:#000
    classDef db fill:#A9DFBF,stroke:#1E8449,stroke-width:2px,color:#000
    classDef notify fill:#FAD7A0,stroke:#CA6F1E,stroke-width:2px,color:#000
    classDef infra fill:#D2B4DE,stroke:#6C3483,stroke-width:2px,color:#000

    subgraph L1["① Fontes Externas"]
        direction LR
        AWS["AWS Health RSS"]:::extern
        AZ["Azure Status"]:::extern
        GCP["GCP API"]:::extern
        GH["GitHub Status"]:::extern
        GL["GitLab Status"]:::extern
        CF["Cloudflare Status"]:::extern
    end

    subgraph L2["② Camada de Apresentação"]
        direction LR
        GW["racoon-gateway<br/>Nginx Unprivileged (:ro)"]:::infra
        UI["racoon-frontend<br/>Next.js 15 + tRPC + Tailwind"]:::service
    end

    subgraph L3["③ Camada de Aplicação e Dados"]
        direction LR
        API["racoon-backend<br/>Go 1.23 API & Poller"]:::service
        DB[("PostgreSQL 16<br/>racoon_postgres_data")]:::db
        RET["Retention Cleaner<br/>internal/poller"]:::service
    end

    subgraph L4["④ Canais de Notificação"]
        direction LR
        SL["Slack"]:::notify
        TM["MS Teams"]:::notify
        WH["CloudEvents v1.0"]:::notify
        EM["Email SMTP"]:::notify
    end

    L1 --> API
    GW --> UI
    GW --> API
    UI <--> API
    API <--> DB
    API --> L4
    RET --> DB
```

### 💻 Stack Tecnológico
| Camada | Tecnologia | Descrição |
| :--- | :--- | :--- |
| **Gateway** | Nginx Unprivileged (`1.31-alpine`) | Proxy reverso de borda com cabeçalhos OWASP e isolamento de rede. |
| **Frontend** | Next.js 15 + React 19 + TypeScript | Interface interativa, BFF tRPC, Tailwind CSS e alternador Dia/Noite. |
| **Map Engine** | D3-Geo + TopoJSON + React Simple Maps | Renderização vetorial de mapas e geolocalização de data centers. |
| **Backend** | Go 1.23 + Echo v4 | API assíncrona, poller concorrente, telemetria `slog` JSON e sondas de saúde. |
| **Banco de Dados** | PostgreSQL 16 (Alpine) | Persistência relacional, migrações embutidas e pool de conexões resiliente. |
| **Segurança** | Anti-SSRF + HMAC-SHA256 | Validação de IPs/esquemas e assinaturas criptográficas de webhooks. |

### 📋 Pré-requisitos
* Docker Desktop 24+ ou Docker Engine com Docker Compose v2.
* 2 GB de memória RAM disponível.
* Portas locais livres: `3000` (ou `80`).

### 🛠️ Implantação e Inicialização Rápida
```bash
# 1. Clonar o repositório
git clone https://github.com/grs89/racoon_insights.git
cd racoon_insights

# 2. Iniciar contêineres com Docker Compose
docker compose up -d --build

# 3. Acessar a interface web
# Abra o navegador em: http://localhost:3000
```

### 🧪 Executando Testes Automatizados
```bash
# Testes do Backend em Go
cd backend && go test ./internal/... -v

# Testes do Frontend em Jest
cd frontend && npm test
```

### 📄 Licença
Distribuído sob a Licença MIT.
