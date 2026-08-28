# 🚀 Guía de Inducción para Desarrolladores Junior (Onboarding)

¡Bienvenido al equipo de **Racoon**! Esta guía ha sido diseñada especialmente para ti. Aquí encontrarás una explicación pedagógica, sin jerga innecesaria y con analogías sencillas, sobre cómo funciona el proyecto, por qué se tomaron ciertas decisiones arquitectónicas y cómo puedes empezar a contribuir código con confianza.

---

## 🗺️ 1. Roadmap de Lectura Sugerido

Sigue este orden recomendado para familiarizarte con el proyecto:

```mermaid
flowchart TD
    A[1. Este Onboarding.md] --> B[2. Home.md & Architecture.md]
    B --> C[3. Installation.md: Levanta el entorno]
    C --> D[4. Usage-Guide.md: Explora la UI]
    D --> E[5. Features.md & Security-and-Privacy.md]
    E --> F[¡Listo para crear tu primer PR!]
```

---

## 💡 2. Conceptos Clave Explicados con Analogías

### ¿Qué es un "BFF" (Backend for Frontend) con tRPC?
> **Analogía:** Imagina un restaurante. El *Frontend* (Next.js) es el cliente en la mesa. El *Backend en Go* es la cocina principal. En lugar de que el cliente vaya a la cocina y tenga que pedir ingredientes en un idioma distinto, el **BFF con tRPC** actúa como un mozo bilingüe que sabe exactamente qué platos existen y no permite pedir nada que no esté en la carta tipada con TypeScript. Si cambias el menú en el backend, TypeScript te avisa de inmediato si hay un error antes de que el código llegue a producción.

### ¿Por qué usamos una arquitectura de 3 capas con Nginx?
> **Analogía:** Es como un castillo con muralla. El **Gateway Nginx** es el portón principal con guardia. Nadie del exterior puede entrar directamente a la tesorería (PostgreSQL) ni a las habitaciones (Go / Next.js). Todas las visitas entran por el portón, son revisadas (cabeceras de seguridad) y Nginx las acompaña a donde deben ir.

### ¿Qué es un "Non-Root User" en Docker?
> **Concepto:** Por defecto, los contenedores corren como el súper usuario `root`. Si un atacante lograra vulnerar la aplicación dentro del contenedor, tendría privilegios totales. Al configurar `USER appuser` o `USER nextjs`, limitamos sus permisos a lo mínimo indispensable para que no pueda alterar el sistema.

### ¿Qué es un "Two-Layer Anti-SSRF"?
> **Concepto:** SSRF (*Server-Side Request Forgery*) ocurre cuando un atacante le pide a nuestro servidor: *"Envía una alerta a http://169.254.169.254 (metadatos internos de AWS)"*. Para evitarlo, Racoon valida la URL en 2 fases: primero rechaza esquemas no web (`file://`, `ftp://`) y luego resuelve el DNS para comprobar que la dirección IP destino no sea una IP privada de nuestra propia red.

---

## 🛠️ 3. Boilerplate: Cómo Crear un Nuevo Componente en el Frontend

Para agregar una nueva tarjeta o widget en el frontend:

```tsx
// frontend/src/components/dashboard/MiNuevoWidget.tsx
"use client";

import React from "react";
import { Activity } from "lucide-react";
import { useTheme } from "@/lib/theme-provider";

interface MiNuevoWidgetProps {
  titulo: string;
  totalIncidentes: number;
}

export function MiNuevoWidget({ titulo, totalIncidentes }: MiNuevoWidgetProps) {
  const { theme } = useTheme(); // Acceso al tema Día / Noche

  return (
    <div className="rounded-xl border border-card-border bg-card p-4 shadow-sm transition-all hover:bg-card-hover">
      <div className="flex items-center space-x-2">
        <Activity className="h-5 w-5 text-amber-500" />
        <h3 className="text-sm font-bold text-foreground">{titulo}</h3>
      </div>
      <p className="mt-2 text-2xl font-mono font-extrabold text-foreground">
        {totalIncidentes}
      </p>
    </div>
  );
}
```

---

## 🧪 4. Comandos de Supervivencia Diaria

```bash
# 1. Levantar todo el stack en Docker
docker compose up -d

# 2. Ver logs en tiempo real del backend
docker compose logs -f backend

# 3. Ver logs en tiempo real del frontend
docker compose logs -f frontend

# 4. Ejecutar tests unitarios en Go
cd backend && go test ./internal/... -v

# 5. Ejecutar tests unitarios en Frontend (Jest)
cd frontend && npm test
```

> [!TIP]
> Si tienes cualquier duda sobre cómo resolver un bug o implementar una nueva funcionalidad, revisa [Features.md](./Features.md) y [Architecture.md](./Architecture.md).
