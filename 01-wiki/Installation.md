# ⚙️ Guía Detallada de Instalación & Despliegue

Este documento describe el procedimiento paso a paso para desplegar **Racoon** en entornos locales de desarrollo y servidores de producción utilizando contenedores Docker.

---

## 📋 Requisitos de Infraestructura

| Requisito | Mínimo Recomendado | Propósito |
| :--- | :--- | :--- |
| **Docker Engine** | v24.0+ o Docker Desktop | Motor de contenerización para aislar los microservicios. |
| **Docker Compose** | v2.20+ (Compose v2) | Orquestador local multi-contenedor (sintaxis sin `version:`). |
| **Memoria RAM** | 2 GB libre | Para la ejecución simultánea de Nginx, Next.js, Go y PostgreSQL. |
| **Almacenamiento** | 3 GB de espacio en disco | Para las imágenes Docker base y volumen de base de datos. |
| **Puertos de Red** | `3000` (o `80`) | Puerto de entrada público expuesto únicamente por el Gateway Nginx. |

---

## 🚀 Despliegue Rápido (Zero-Config)

Racoon implementa una filosofía **Zero-Config**: no necesitas crear ni configurar archivos `.env` manualmente antes de iniciar.

```bash
# 1. Clonar el repositorio
git clone https://github.com/grs89/racoon_insights.git
cd racoon_insights

# 2. Construir e iniciar todos los contenedores en segundo plano
docker compose up -d --build
```

### Verificación del Estado de los Contenedores
```bash
docker compose ps
```
Deberás ver los 4 servicios en estado `healthy`:
* `racoon-gateway` (Nginx Unprivileged en puertos `80` y `3000`)
* `racoon-frontend` (Next.js 15 UI)
* `racoon-backend` (Go 1.23 API & Scrapers)
* `racoon-postgres` (PostgreSQL 16)

---

## 🛠️ Desarrollo Local (Sin Docker)

Si deseas modificar el código en caliente en tu máquina local:

### 1. Levantar únicamente la Base de Datos
```bash
docker run -d --name racoon-local-pg \
  -e POSTGRES_DB=racoon \
  -e POSTGRES_USER=racoon \
  -e POSTGRES_PASSWORD=racoon_secret \
  -p 5432:5432 \
  postgres:16-alpine
```

### 2. Ejecutar el Backend en Go
```bash
cd backend
export DATABASE_URL="postgres://racoon:racoon_secret@localhost:5432/racoon?sslmode=disable"
export PORT="8080"
go run ./cmd/server
```

### 3. Ejecutar el Frontend en Next.js
```bash
cd frontend
export GO_BACKEND_URL="http://localhost:8080"
npm install --legacy-peer-deps
npm run dev
```

Abre [http://localhost:3000](http://localhost:3000) para acceder a la aplicación.

---

## 🚨 Solución de Problemas Frecuentes (Troubleshooting)

> [!WARNING]
> **Error: `bind: address already in use` (Puerto 3000 u 80 ocupado)**
> Si otro proceso en tu máquina utiliza el puerto `3000` u `80`, puedes reasignarlo sin modificar el código:
> ```bash
> PORT=3001 HTTP_PORT=8081 docker compose up -d
> ```

> [!NOTE]
> **Reinicio Limpio de Base de Datos**
> Si deseas purgar los datos y reiniciar el Asistente de Configuración (Wizard) desde cero:
> ```bash
> docker compose down -v
> docker compose up -d
> ```
